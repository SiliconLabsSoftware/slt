# Old `*.cancel` files are removed by base name

`cleanupCancelFiles` runs at the start of a Conan install. It deletes `*.cancel` files next to the executable whose name is not `<current-pid>.cancel`.

The keep check used `strings.Contains` on the full path. A PID whose digits appear in the executable directory (common for the Go test binary under the build cache, and for a short PID such as `1`) made every cancel file look current, so stale files were left in place. A PID that is a prefix of another file name (`123` vs `1234.cancel`) had the same effect.

The check compares `filepath.Base` to `<pid>.cancel`. Only the file for the running process is kept.
