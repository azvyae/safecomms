package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/muesli/termenv"
	"github.com/pion/stun/v4"
	"golang.org/x/term"

	"github.com/azvyae/safecomms/internal/rendezvous"
	"github.com/azvyae/safecomms/internal/update"
)

// Two destinations show whether the router keeps one public port. Some providers
// catch everything on port 53, then the third one, by the same company, is asked.
var natServers = [3]string{"stun.cloudflare.com:3478", "stun.cloudflare.com:53", "turn.cloudflare.com:3478"}

// doctor prints the checklist. It returns 1 when something failed.
func doctor(out io.Writer, c config) int {
	code := 0
	say := func(state, format string, a ...any) {
		if state == "FAIL" {
			code = 1
		}
		fmt.Fprintf(out, "%-4s  %s\n", state, fmt.Sprintf(format, a...))
	}
	say("OK", "This is SafeComms %s on %s/%s.", version, runtime.GOOS, runtime.GOARCH)
	checkVersion(say, c.updater)
	checkTerminal(say)
	if checkTime(say, c.server) {
		checkChannel(say, c.server)
	}
	checkNetwork(say, c)
	checkProxy(say, os.Getenv)
	return code
}

// checkVersion only looks. u is nil when updates are off.
func checkVersion(say sayer, u *update.Updater) {
	if u == nil {
		say("OK", "The update check is turned off.")
		return
	}
	if !update.Released(version) {
		say("OK", "This is not a released version, so it does not update itself.")
		return
	}
	switch latest, newer, err := u.Check(context.Background(), version); {
	case err != nil:
		say("WARN", "The newest version could not be looked up (%v).", err)
	case newer:
		say("WARN", "SafeComms %s is available. The next start installs it, or: safecomms update", latest)
	default:
		say("OK", "This is the newest version.")
	}
}

type sayer func(state, format string, a ...any)

func checkTerminal(say sayer) {
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		say("WARN", "The output is not a terminal. The full screen needs one, --plain does not.")
		return
	}
	if !consoleReady() {
		say("FAIL", "This console does not understand escape sequences. Use Windows Terminal, or start with --plain.")
		return
	}
	say("OK", "This is a terminal that can show the full screen.")
	if utf8Terminal(runtime.GOOS, os.Getenv) {
		say("OK", "The terminal uses UTF-8.")
	} else {
		say("WARN", "The language setting is not UTF-8, so lines are drawn in ASCII. Set LANG to a UTF-8 language to change that.")
	}
	switch termenv.NewOutput(os.Stdout).EnvColorProfile() {
	case termenv.TrueColor:
		say("OK", "Colours: 24 bit.")
	case termenv.ANSI256:
		say("OK", "Colours: 256. Picture previews are a little rougher.")
	default:
		say("WARN", "Colours: 16 or none, so pictures have no preview in the terminal. /open still shows them.")
	}
}

func checkTime(say sayer, server string) bool {
	day, err := rendezvous.Day(context.Background(), server)
	if err != nil {
		say("FAIL", "%s (%v). Check the internet connection, a firewall or a company proxy.", server, err)
		return false
	}
	say("OK", "%s answers. Its day is %s.", server, day)
	return true
}

func checkChannel(say sayer, server string) {
	const advice = "A firewall or proxy may block WebSockets. Try another network."
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var id [32]byte
	rand.Read(id[:])
	conn, err := rendezvous.Join(ctx, server, hex.EncodeToString(id[:]))
	if err != nil {
		say("FAIL", "A channel cannot be opened (%v). %s", err, advice)
		return
	}
	defer conn.Close()
	if e, err := conn.Next(ctx); err != nil || e.Type != "wait" {
		say("FAIL", "The rendezvous did not offer a channel. %s", advice)
		return
	}
	say("OK", "The rendezvous opens channels.")
}

func checkNetwork(say sayer, c config) {
	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		say("FAIL", "UDP cannot be used on this computer (%v). Direct links need it.", err)
		return
	}
	defer conn.Close()
	if len(c.stun) == 0 {
		say("WARN", "No STUN server is set, so only links inside one network can work.")
		return
	}
	mapped, err := publicAddress(conn, c.stun[0])
	if err != nil {
		say("FAIL", "UDP does not get through to %s. Direct links will not work here: try another network or a phone hotspot, or turn off the VPN.", c.stun[0])
		return
	}
	shown := maskAddress(mapped.Addr())
	if c.showAddr {
		shown = mapped.Addr().String()
	}
	say("OK", "UDP works. The public address is %s: %s.", shown, addressKind(mapped.Addr()))

	first, err1 := publicAddress(conn, natServers[0])
	second, err2 := publicAddress(conn, natServers[1])
	if err2 != nil {
		second, err2 = publicAddress(conn, natServers[2])
	}
	switch {
	case err1 != nil || err2 != nil:
		say("WARN", "The kind of NAT could not be tested because a second STUN port did not answer.")
	case first == second:
		say("OK", "The router keeps one public port, direct links should work.")
	default:
		say("WARN", "Strict NAT: a direct link only works if the other side's network is open. Try another network or a hotspot.")
	}
}

// publicAddress asks a STUN server which address our socket has outside.
func publicAddress(conn *net.UDPConn, server string) (netip.AddrPort, error) {
	to, err := net.ResolveUDPAddr("udp4", server)
	if err != nil {
		return netip.AddrPort{}, err
	}
	req, err := stun.Build(stun.TransactionID, stun.BindingRequest)
	if err != nil {
		return netip.AddrPort{}, err
	}
	buf := make([]byte, 1500)
	for range 3 {
		if _, err := conn.WriteToUDP(req.Raw, to); err != nil {
			return netip.AddrPort{}, err
		}
		conn.SetReadDeadline(time.Now().Add(1500 * time.Millisecond))
		for {
			n, err := conn.Read(buf)
			if err != nil {
				break
			}
			res := &stun.Message{Raw: append([]byte(nil), buf[:n]...)}
			var addr stun.XORMappedAddress
			if res.Decode() != nil || res.TransactionID != req.TransactionID || addr.GetFrom(res) != nil {
				continue
			}
			ip, ok := netip.AddrFromSlice(addr.IP)
			if !ok {
				continue
			}
			return netip.AddrPortFrom(ip.Unmap(), uint16(addr.Port)), nil
		}
	}
	return netip.AddrPort{}, errors.New("no answer")
}

func maskAddress(a netip.Addr) string {
	if a.Is4() {
		b := a.As4()
		return fmt.Sprintf("%d.%d.x.x", b[0], b[1])
	}
	b := a.As16()
	return fmt.Sprintf("%x:%x:...", uint16(b[0])<<8|uint16(b[1]), uint16(b[2])<<8|uint16(b[3]))
}

func addressKind(a netip.Addr) string {
	locals, _ := net.InterfaceAddrs()
	for _, l := range locals {
		if p, err := netip.ParsePrefix(l.String()); err == nil && p.Addr().Unmap() == a {
			return "this computer has it itself, there is no NAT"
		}
	}
	return "it belongs to the router (NAT)"
}

func checkProxy(say sayer, env func(string) string) {
	var seen []string
	for _, k := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		if env(k) != "" {
			seen = append(seen, k)
		}
	}
	if len(seen) == 0 {
		say("OK", "No proxy is set.")
		return
	}
	say("WARN", "A proxy is set (%s). It is used to reach the rendezvous, never for the direct link.", strings.Join(seen, ", "))
}
