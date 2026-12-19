# SLT GUI (slt-gui)

SLT GUI App

## Runtime

Use Node.js `22.12.0` with npm 10 or newer for development, build, and test.
The `node20` build target in `quasar.config.js` controls generated Electron
code compatibility; it does not lower the Node.js version required to run the
toolchain.

## Install the dependencies
```bash
yarn
# or
npm install
```

### Start the app in development mode (hot-code reloading, error reporting, etc.)
```bash
quasar dev
```


### Lint the files
```bash
yarn lint
# or
npm run lint
```


### Format the files
```bash
yarn format
# or
npm run format
```



### Build the app for production
```bash
quasar build
```

### Customize the configuration
See [Configuring quasar.config.js](https://v2.quasar.dev/quasar-cli-vite/quasar-config-js).
