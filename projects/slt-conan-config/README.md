# Conan Config for SLT Package Manager

## Usage

```
conan config install </path/to/this/repo>
conan remote login -p <token> development <username>
```

where the `<path>` can be a local file system path or an URL and `<token>` is
an Artifactory access token for `<username>`, generated through the UI at
<https://artifactory.silabs.net>.


**Note** : The `conan remote login -p <token> development <username> ` might fail due to `Unable to connect to remote development` issue. In that case users need to install pip_system_certs 
```
pip3 install pip_system_certs==4.0
```


## Contents

### settings.yml

Custom settings.yml that removes non-desktop-PC OSes, architectures and compilers and adds:

* Embedded RTOSes to `os`
* M-profile Cortex architectures to `arch`
* Embedded compilers to `compiler`

### Profiles

Profiles for GCC, IAR and LLVM for ARM M-profile, and GCC for RV32.

**TODO**: Should profiles for ARM be generic or arch-specific? If arch-specific, we need a way for user to configure v7em (Si917) vs v8m (Series 2 + SixG30x) vs v8.1m (SixG35x).

### global.conf

Set default host profile to gcc-arm, use Artifactory cert.

**TODO**: Cert config must be removed to use with public Artifactory server.

### Generators

TODO
