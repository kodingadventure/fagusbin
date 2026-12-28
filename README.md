# fagusbin

A Go module that carries the [Fagus](https://github.com/nforst/fagus) HTML-to-PDF program, so the users of your application do not have to install it.

**Unofficial:** this module is not made or endorsed by the Fagus project, and it is not a client library. It gives you the path of the program; your application runs it.

## Use it

It needs Go 1.26 or later.

```sh
go get github.com/kodingadventure/fagusbin
```

`Path` unpacks the program and returns where it is:

```go
package main

import (
	"fmt"
	"log"
	"os/exec"

	"github.com/kodingadventure/fagusbin"
)

func main() {
	path, err := fagusbin.Path()
	if err != nil {
		log.Fatal(err)
	}
	out, err := exec.Command(path, "--version").Output()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(string(out))
}
```

With [makereport](https://github.com/kodingadventure/makereport):

```go
package main

import (
	"log"
	"os"

	"github.com/kodingadventure/fagusbin"
	"github.com/kodingadventure/makereport"
)

func main() {
	engine := makereport.New()
	if os.Getenv("MAKEREPORT_PDF_ENGINE") == "" { // let an operator choose another Fagus
		path, err := fagusbin.Path()
		if err != nil {
			log.Fatal(err)
		}
		engine.SetPDFEngine(path)
	}
	// Use the engine as usual.
}
```

## What it does

`Path` writes the program to `<user cache folder>/fagusbin/<version>-<hash>/`, where the user cache folder is what [`os.UserCacheDir`](https://pkg.go.dev/os#UserCacheDir) returns. The file is `fagus`, or `fagus.exe` on Windows.

- A file that is already there is reused. A missing or changed file is written again.
- The SHA-256 of the program is checked on every call, so call `Path` once, when your application starts.
- `PATH` is never searched.
- Folders of older versions are not deleted. You can delete them yourself.

`PathIn(dir)` does the same below a folder of your choice. Only the user that runs your application should be able to write to it.

### Long-running processes

A cache folder can be cleared while your application runs, by a cleaning tool or by the user. The path you hold then points to nothing, and starting the program fails until you call `Path` again. For a server or another process that runs for a long time, use `PathIn` with a data folder of your application:

```go
path, err := fagusbin.PathIn("/var/lib/myapp/fagusbin")
```

## Platforms and size

| OS | Architecture |
| --- | --- |
| Linux | amd64 |
| Linux | arm64 |
| macOS | amd64 (Intel) |
| macOS | arm64 (Apple silicon) |
| Windows | amd64 |

On any other platform your application still builds, and `Path` and `PathIn` return an error.

The Linux programs are the musl builds of Fagus. They are linked statically, so they also run on glibc systems such as Debian and Ubuntu.

- Your application grows by about 13 MB, because it holds the program of its own platform only, compressed.
- The unpacked program takes 26 to 33 MB on disk.
- The module download is about 66 MB per version, because it holds the programs of all five platforms.

## Containers

The program needs a folder that is writable and that allows programs to run. With a read-only root filesystem, mount one and pass it to `PathIn`:

```sh
docker run --read-only --tmpfs /tmp:exec your-image
```

```go
path, err := fagusbin.PathIn("/tmp/fagusbin")
```

Docker mounts a `--tmpfs` folder with `noexec` unless you add `exec`. On a `noexec` mount, `PathIn` succeeds, but starting the program fails with `permission denied`.

## Not verified yet

- How antivirus software on Windows treats the unpacked program.
- A macOS application that is notarized or downloaded through a browser.

## License

The code of this module is [MIT](LICENSE). Fagus is licensed under MIT or Apache-2.0.

The simplest way to comply is to include these three files with an application that carries the program:

- [`third_party/fagus/LICENSE-MIT`](third_party/fagus/LICENSE-MIT)
- [`third_party/fagus/LICENSE-APACHE`](third_party/fagus/LICENSE-APACHE)
- [`third_party/fagus/THIRD-PARTY-NOTICES`](third_party/fagus/THIRD-PARTY-NOTICES)

## Maintaining

To carry another Fagus release:

1. Run `bash scripts/update.sh <version>`, for example `1.5.1`.
2. Write the `CHANGELOG.md` entry.
3. Open a pull request and wait for the `ci` check.

A release of this module is a `vX.Y.Z` tag. The number is this module's own, not the Fagus version. A published tag is never reused.
