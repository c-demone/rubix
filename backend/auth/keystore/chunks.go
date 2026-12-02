package keystore

// Windows Credential Manager limits one credential to 2,560 bytes
// (CRED_MAX_CREDENTIAL_BLOB_SIZE), and a base64 PFX certificate is often
// larger. Secrets are split into chunks stored as separate credentials:
// chunk 0 under the base name, chunk i under "<base>#<i>". These helpers are
// plain Go so they are tested on every platform.

// chunkSize stays under the 2,560-byte limit.
const chunkSize = 2048

// split cuts v into chunks of at most chunkSize bytes; an empty value is one
// empty chunk, so it can still be stored and read back.
func split(v string) []string {
	if v == "" {
		return []string{""}
	}
	var out []string
	for len(v) > chunkSize {
		out = append(out, v[:chunkSize])
		v = v[chunkSize:]
	}
	return append(out, v)
}

// chunkName is the credential name of chunk i.
func chunkName(base string, i int) string {
	if i == 0 {
		return base
	}
	return base + "#" + itoa(i)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	n := len(b)
	for ; i > 0; i /= 10 {
		n--
		b[n] = byte('0' + i%10)
	}
	return string(b[n:])
}

// parseCount reads the chunk count kept in chunk 0's comment; anything
// unreadable means a single chunk (values written before chunking existed).
func parseCount(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 1
		}
		n = n*10 + int(c-'0')
	}
	if n < 1 {
		return 1
	}
	return n
}
