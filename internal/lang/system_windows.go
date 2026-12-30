package lang

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var userLocale = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultLocaleName")

// systemLocale is the name of the user's locale, such as "id-ID".
func systemLocale(func(string) string) string {
	var name [85]uint16 // LOCALE_NAME_MAX_LENGTH
	if userLocale.Find() != nil {
		return ""
	}
	if n, _, _ := userLocale.Call(uintptr(unsafe.Pointer(&name[0])), uintptr(len(name))); n == 0 {
		return ""
	}
	return windows.UTF16ToString(name[:])
}
