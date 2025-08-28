package websocketd

// trimEOL cuts unixy style \n and windowsy style \r\n suffix from the string
func TrimEOL(s string) []byte {
	lns := len(s)
	if lns > 0 && s[lns-1] == '\n' {
		lns--
		if lns > 0 && s[lns-1] == '\r' {
			lns--
		}
	}
	return []byte(s[:lns])
}
