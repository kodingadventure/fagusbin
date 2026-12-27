//go:build !((darwin && !ios && (amd64 || arm64)) || (linux && !android && (amd64 || arm64)) || (windows && amd64))

package fagusbin

// No program is bundled for this platform.
var packed []byte

const sum = ""
