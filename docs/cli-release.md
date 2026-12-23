# CLI release archives

Set `internal/link.CompilerVersion` to the intended release version. Run
`make package-cli` with Go 1.27.1 and Python 3.10 or later from a clean checkout.
This builds Linux, macOS and Windows executables for amd64 and arm64 with
cgo disabled and build-machine paths stripped. Archives include the project
license and dependency notices. The command only writes local artifacts.

From the corresponding `out/release/v<version>/` directory, verify the six
archives with `sha256sum -c SHA256SUMS`. Test extracted binaries outside the
checkout. The CLI release smoke workflow exercises a trimmed build on all
three operating systems using the installed Go toolchain with module
downloads disabled. It checks SDK initialization, generation, the site
template and comparison of a Go program with its TypeScript output.

Use a signed Git tag matching the compiler version. Attach the six archives
and `SHA256SUMS` to the matching GitHub release. Check the downloaded files
against the locally generated checksums before announcing the release.
