package utils

import "strings"

// IsSAPConnectionStringValid validates the connection-string BNF documented by SAP GUI 8.00.
func IsSAPConnectionStringValid(connStr string) bool {
	connStr = strings.TrimSpace(connStr)
	if !strings.HasPrefix(connStr, "/") {
		return false
	}

	parts := strings.Split(connStr[1:], "/")
	for pos := 0; pos < len(parts); {
		switch parts[pos] {
		case "H":
			next, ok := parseSAPHostService(parts, pos)
			if !ok {
				return false
			}
			if next == len(parts) {
				return true
			}
			if parts[next] == "P" {
				if next+1 >= len(parts) || !isSAPASCIIValue(parts[next+1]) {
					return false
				}
				next += 2
			}
			if next == len(parts) {
				return false
			}
			pos = next
		case "M":
			return pos+6 == len(parts) &&
				parts[pos+2] == "S" && parts[pos+4] == "G" &&
				isSAPHost(parts[pos+1]) && isSAPService(parts[pos+3]) &&
				isSAPASCIIValue(parts[pos+5])
		case "R":
			return pos+4 == len(parts) &&
				parts[pos+2] == "G" &&
				isSAPASCIIValue(parts[pos+1]) && isSAPASCIIValue(parts[pos+3])
		default:
			return false
		}
	}
	return false
}

func parseSAPHostService(parts []string, pos int) (int, bool) {
	if pos+4 > len(parts) || parts[pos] != "H" || parts[pos+2] != "S" {
		return pos, false
	}
	return pos + 4, isSAPHost(parts[pos+1]) && isSAPService(parts[pos+3])
}

func isSAPHost(value string) bool {
	return isSAPIPv4Address(value) || isSAPHostname(value)
}

func isSAPHostname(value string) bool {
	if value == "" || len(value) > 253 || strings.HasSuffix(value, ".") {
		return false
	}
	for _, label := range strings.Split(value, ".") {
		if label == "" || len(label) > 63 || !isSAPASCIIAlphaNumeric(label[0]) || !isSAPASCIIAlphaNumeric(label[len(label)-1]) {
			return false
		}
		for i := 1; i < len(label)-1; i++ {
			if !isSAPASCIIAlphaNumeric(label[i]) && label[i] != '-' {
				return false
			}
		}
	}
	return true
}

func isSAPIPv4Address(value string) bool {
	parts := strings.Split(value, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if len(part) < 1 || len(part) > 3 {
			return false
		}
		n := 0
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return false
			}
			n = n*10 + int(part[i]-'0')
		}
		if n > 255 {
			return false
		}
	}
	return true
}

func isSAPService(value string) bool {
	if value == "" {
		return false
	}

	hasLetter := false
	for i := 0; i < len(value); i++ {
		char := value[i]
		if char >= '0' && char <= '9' {
			continue
		}
		if (char >= 'A' && char <= 'Z') || (char >= 'a' && char <= 'z') {
			hasLetter = true
			continue
		}
		if char != '-' || i == 0 || i == len(value)-1 {
			return false
		}
	}
	return hasLetter || strings.IndexFunc(value, func(r rune) bool { return r < '0' || r > '9' }) == -1
}

func isSAPASCIIValue(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] > 0x7f || value[i] == '/' {
			return false
		}
	}
	return true
}

func isSAPASCIIAlphaNumeric(value byte) bool {
	return value >= '0' && value <= '9' || value >= 'A' && value <= 'Z' || value >= 'a' && value <= 'z'
}
