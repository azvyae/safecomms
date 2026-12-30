//go:build !windows

package lang

func systemLocale(env func(string) string) string { return localeOf(env) }
