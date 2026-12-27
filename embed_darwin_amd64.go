//go:build !ios

package fagusbin

import _ "embed"

//go:embed bin/darwin_amd64.gz
var packed []byte

// sum is the SHA-256 of the program before compression.
const sum = sumDarwinAMD64
