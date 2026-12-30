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

	"github.com/azvyae/safecomms/internal/lang"
	"github.com/azvyae/safecomms/internal/rendezvous"
	"github.com/azvyae/safecomms/internal/update"
)

// Two destinations show whether the router keeps one public port. Some providers
// catch everything on port 53, then the third one, by the same company, is asked.
var natServers = [3]string{"stun.cloudflare.com:3478", "stun.cloudflare.com:53", "turn.cloudflare.com:3478"}

// doctor prints the checklist. It returns 1 when something failed.
func doctor(out io.Writer, c config) int {
	code := 0
	l := c.lang
	say := func(state state, format string, a ...any) {
		if state == bad {
			code = 1
		}
		fmt.Fprintf(out, "%-6s%s\n", [...]string{l.DocOK, l.DocWarn, l.DocFail}[state], fmt.Sprintf(format, a...))
	}
	say(good, l.DocThis, version, runtime.GOOS, runtime.GOARCH)
	checkVersion(say, l, c.updater)
	checkTerminal(say, l)
	if checkTime(say, l, c.server) {
		checkChannel(say, l, c.server)
	}
	checkNetwork(say, c)
	checkProxy(say, l, os.Getenv)
	return code
}

// checkVersion only looks. u is nil when updates are off.
func checkVersion(say sayer, l *lang.Language, u *update.Updater) {
	if u == nil {
		say(good, l.DocUpdateOff)
		return
	}
	if !update.Released(version) {
		say(good, l.DocUpdateDev)
		return
	}
	switch latest, newer, err := u.Check(context.Background(), version); {
	case err != nil:
		say(warn, l.DocUpdateFail, l.Error(err))
	case newer:
		say(warn, l.DocUpdateNew, latest)
	default:
		say(good, l.DocUpdateGood)
	}
}

// state is how a check went.
type state int

const (
	good state = iota
	warn
	bad
)

type sayer func(state state, format string, a ...any)

func checkTerminal(say sayer, l *lang.Language) {
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		say(warn, l.DocNoTerminal)
		return
	}
	if !consoleReady() {
		say(bad, l.DocOldConsole)
		return
	}
	say(good, l.DocTerminal)
	if utf8Terminal(runtime.GOOS, os.Getenv) {
		say(good, l.DocUTF8)
	} else {
		say(warn, l.DocNoUTF8)
	}
	switch termenv.NewOutput(os.Stdout).EnvColorProfile() {
	case termenv.TrueColor:
		say(good, l.DocColour24)
	case termenv.ANSI256:
		say(good, l.DocColour256)
	default:
		say(warn, l.DocColour16)
	}
}

func checkTime(say sayer, l *lang.Language, server string) bool {
	day, err := rendezvous.Day(context.Background(), server)
	if err != nil {
		say(bad, l.DocServerFail, server, l.Error(err))
		return false
	}
	say(good, l.DocServer, server, day)
	return true
}

func checkChannel(say sayer, l *lang.Language, server string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var id [32]byte
	rand.Read(id[:])
	conn, err := rendezvous.Join(ctx, server, hex.EncodeToString(id[:]))
	if err != nil {
		say(bad, l.DocChannelFail, l.Error(err), l.DocSocketAdvice)
		return
	}
	defer conn.Close()
	if e, err := conn.Next(ctx); err != nil || e.Type != "wait" {
		say(bad, l.DocChannelNone, l.DocSocketAdvice)
		return
	}
	say(good, l.DocChannel)
}

func checkNetwork(say sayer, c config) {
	l := c.lang
	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		say(bad, l.DocNoUDP, l.Error(err))
		return
	}
	defer conn.Close()
	if len(c.stun) == 0 {
		say(warn, l.DocNoSTUN)
		return
	}
	mapped, err := publicAddress(conn, c.stun[0])
	if err != nil {
		say(bad, l.DocUDPFail, c.stun[0])
		return
	}
	shown := maskAddress(mapped.Addr())
	if c.showAddr {
		shown = mapped.Addr().String()
	}
	say(good, l.DocUDP, shown, addressKind(l, mapped.Addr()))

	first, err1 := publicAddress(conn, natServers[0])
	second, err2 := publicAddress(conn, natServers[1])
	if err2 != nil {
		second, err2 = publicAddress(conn, natServers[2])
	}
	switch {
	case err1 != nil || err2 != nil:
		say(warn, l.DocNATUnknown)
	case first == second:
		say(good, l.DocNATGood)
	default:
		say(warn, l.DocNATStrict)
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

func addressKind(l *lang.Language, a netip.Addr) string {
	locals, _ := net.InterfaceAddrs()
	for _, own := range locals {
		if p, err := netip.ParsePrefix(own.String()); err == nil && p.Addr().Unmap() == a {
			return l.DocOwnAddress
		}
	}
	return l.DocNATAddress
}

func checkProxy(say sayer, l *lang.Language, env func(string) string) {
	var seen []string
	for _, k := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		if env(k) != "" {
			seen = append(seen, k)
		}
	}
	if len(seen) == 0 {
		say(good, l.DocNoProxy)
		return
	}
	say(warn, l.DocProxy, strings.Join(seen, ", "))
}
