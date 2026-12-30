//go:build unix

package update

import "syscall"

func restart(path string, args, env []string) (int, error) {
	return 1, syscall.Exec(path, args, env)
}
