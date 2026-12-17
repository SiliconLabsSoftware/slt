# Executable-relative Conan homes retain their native path

When `SLT_CONAN_HOME` is unset, `GetConanHomeDir` can derive the Conan home
from the running `conan_engine` installation directory. If that derived
`installs/conan` directory already exists, the function returns that
filesystem path.

When Windows UNC handling is enabled, a native derived path receives one
`\\?\` prefix. A derived path that already begins with that prefix is returned
unchanged so callers never receive a duplicated prefix in `CONAN_HOME`.
