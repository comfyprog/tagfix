package encoding

import "golang.org/x/text/encoding/charmap"

func FixEncoding(s string) string {
	bytes := make([]byte, 0, len(s))
	for _, r := range s {
		if r > 0xFF {
			bytes = append(bytes, '?')
		} else {
			bytes = append(bytes, byte(r))
		}
	}

	decoder := charmap.Windows1251.NewDecoder()
	result, _ := decoder.String(string(bytes))
	return result
}
