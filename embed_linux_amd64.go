//go:build !android

package fagusbin

import _ "embed"

//go:embed bin/linux_amd64.gz
var packed []byte

// sum is the SHA-256 of the program before compression.
const sum = sumLinuxAMD64
