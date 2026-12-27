package fagusbin

import _ "embed"

//go:embed bin/windows_amd64.gz
var packed []byte

// sum is the SHA-256 of the program before compression.
const sum = sumWindowsAMD64
