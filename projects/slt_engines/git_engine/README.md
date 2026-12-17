# Git installer engine

this is just initial prototype how to use Go adapter pack to operate with Studio V5 adapter pack Git

## Setup instruction for Windows
- Install latest go distribution from https://go.dev/dl/
- cd "slt\slt_cli\"
- "go build"
- cd "slt\slt_engines\git_engine"
- "go build"
- create "\<userhome>\\.silabs\slt\engines\gitengine" folder
- copy "gitengine.exe" and "gitengine.json" from "slt\slt_engines\git_engine" to "\<userhome>\\.silabs\slt\engines\gitengine"
- copy "SimplicityStudio_v5\developer\adapter_packs\git" to "\<userhome>\\.silabs\slt\engines"
- copy "slt\slt_engines\git_engine\git.json" to "\<userhome>\\.silabs\slt\engines\git"
- cd to "slt\slt_cli\"
- run "slt install 1123 --path \<path to empty folder to clone>
- "ssh://git@stash.silabs.com/simplicity_studio/slt.git" shall be successfully cloned to the above folder