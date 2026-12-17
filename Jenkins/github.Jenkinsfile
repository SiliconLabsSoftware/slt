#!/usr/bin/env groovy
@Library('studio_pipeline_shared')_ // '_' must be here unless we're importing!
import com.silabs.BaseCbsPipeline
import com.silabs.SignUtils
import java.text.SimpleDateFormat

signUtils = new SignUtils(this)

// Machine Label Constants
LINUX_LABEL = 'linux64'
WINDOWS_LABEL = 'win64-onprem'
MAC_LABEL = 'm1-macosx-sonoma'
SUPPORTED_MACHINES = [ LINUX_LABEL, WINDOWS_LABEL, MAC_LABEL ]

LINUX_NVM_DIR = '/opt/jenkins/nvm-0.39.7'

FORCE_SIGN = false

// Build Constants
// TODO: Correct these paths
UNIT_TEST_PATH = 'test-report.xml'
UNIT_TEST_LOG_WIN = 'test-report-win.xml'
UNIT_TEST_LOG_LINUX = 'test-report-linux.xml'
UNIT_TEST_LOG_MAC = 'test-report-mac.xml'
COVERAGE_FILE = 'coverage.txt'
COVERAGE_CLASSES_PATH = 'classes'
SONAR_JAR = 'sonar-scanner-cli-4.7.0.2747.jar'
SONAR_PRIMARY_BRANCH = 'main'

// Go library locations
GO_ARTIFACTORY_LOC = 'https://artifactory-local.silabs.net/artifactory/studio-generic-development/buildtools/go'
GO_LIBARIES = [
    "${LINUX_LABEL}" : "${GO_ARTIFACTORY_LOC}/go1.27.1.linux-amd64.tar.gz",
    "${WINDOWS_LABEL}" : "${GO_ARTIFACTORY_LOC}/go1.27.1.windows-amd64.zip",
    "${MAC_LABEL}" : "${GO_ARTIFACTORY_LOC}/go1.27.1.darwin-arm64.tar.gz"
]
GO_JUNIT_LIBARIES = [
    "${LINUX_LABEL}" : "${GO_ARTIFACTORY_LOC}/go-junit-report-v2.1.0-linux-amd64.tar.gz",
    "${WINDOWS_LABEL}" : "${GO_ARTIFACTORY_LOC}/go-junit-report-v2.1.0-windows-amd64.zip",
    "${MAC_LABEL}" : "${GO_ARTIFACTORY_LOC}/go-junit-report-v2.1.0-darwin-arm64.tar.gz"
]

ARTIFACTORY_CACHE_URL = 'studio-generic-development/slt/mvp'

// PR Variables
UPSTREAM_REPO_PROJECT = 'SiliconLabsSoftware'
REPO_PROJECT = env.CHANGE_FORK ?: 'SiliconLabsSoftware'

// Runtime Setup property - path:name
BUILD_FOLDERS = [:]
TEST_FOLDERS = [:]
FILES_TO_PUBLISH = []
SLT_VERSION = '0.0.1'

/* Any commands that should be run first */
def runInitCmds() {
    sh 'hostname'
    echo "${env.NODE_NAME}"
    sh 'printenv | sort'
}

def isMacNode() {
    return agentLabel().contains('mac')
}

def isLinuxNode() {
    return agentLabel().contains('linux')
}

def isWinNode() {
    return agentLabel().contains('win')
}

def goBinLoc() {
    def goLoc = "${pwd()}/go/bin/go".replace('\\', '/')
    sh "ls -al ${goLoc}"
    return goLoc
}

def goJunitBinLoc() {
    def goLoc = "${pwd()}/go-junit-report".replace('\\', '/')
    sh "ls -al ${goLoc}"
    return goLoc
}

def agentLabel() {
    def label = SUPPORTED_MACHINES.find { env.NODE_LABELS.contains(it) }
    if (label) return label
    return isUnix() ? LINUX_LABEL : WINDOWS_LABEL
}

def pullRequestRefspec() {
    def pullRequestId = env.CHANGE_ID?.trim()
    if (!pullRequestId) {
        return null
    }

    def targetBranch = env.CHANGE_TARGET?.trim()
    if (!targetBranch) {
        error('CHANGE_TARGET is required for pull request checkouts')
    }

    return "+refs/pull/${pullRequestId}/head:refs/remotes/origin/PR-${pullRequestId} " +
           "+refs/heads/${targetBranch}:refs/remotes/origin/${targetBranch}"
}

def verifyPullRequestTargetRef() {
    def targetBranch = env.CHANGE_TARGET?.trim()
    if (env.CHANGE_ID?.trim() && targetBranch) {
        withEnv(["PR_TARGET_BRANCH=${targetBranch}"]) {
            sh label: "Verify PR target ${targetBranch}",
               script: 'git show-ref --verify "refs/remotes/origin/${PR_TARGET_BRANCH}"'
        }
    }
}

def checkoutPullRequestRefs(repoName) {
    def refspec = pullRequestRefspec()
    if (!refspec) {
        return
    }

    def pullRequestId = env.CHANGE_ID.trim()
    def remoteUrl = "https://github.com/${UPSTREAM_REPO_PROJECT}/${repoName}.git"
    checkout poll: false,
             scm: [$class: 'GitSCM',
             branches: [[name: "*/PR-${pullRequestId}"]],
             browser: [$class: 'GithubWeb', repoUrl: "https://github.com/${UPSTREAM_REPO_PROJECT}/${repoName}"],
             extensions: [[$class: 'CloneOption', noTags: true, honorRefspec: true]],
             userRemoteConfigs: [[credentialsId: 'github-app',
                                  url: remoteUrl,
                                  refspec: refspec]]]
    verifyPullRequestTargetRef()
}

def cloneBuildRepos(workspaceName, repoName, repoBranchName, repoProject = null) {
    runInitCmds()
    def effectiveRepoProject = repoProject ?: REPO_PROJECT
    def remoteUrl = "https://github.com/${effectiveRepoProject}/${repoName}.git"
    def branchSpec = "*/${repoBranchName}"
    def extensions = [[$class: 'ScmName', name: "${repoName}"], [$class: 'CleanCheckout']]
    def remoteConfig = [credentialsId: 'github-app', url: remoteUrl]
    // Fetch PR source and target together while github-app credentials are active.
    if (env.CHANGE_ID?.trim()) {
        remoteUrl = "https://github.com/${UPSTREAM_REPO_PROJECT}/${repoName}.git"
        branchSpec = "*/PR-${env.CHANGE_ID}"
        remoteConfig = [credentialsId: 'github-app',
                        url: remoteUrl,
                        refspec: pullRequestRefspec()]
        extensions << [$class: 'CloneOption', noTags: true, honorRefspec: true]
    }
    // Make sure we have the new branch checked out
    dir("${workspaceName}") {
        
        echo "Clone '${repoName}' into '${workspaceName}' from '${remoteUrl}' with branch '${branchSpec}'"
        checkout poll: false,
                 scm: [$class: 'GitSCM',
                 branches:  [[name: branchSpec]],
                 browser: [$class: 'GithubWeb', repoUrl: "https://github.com/${effectiveRepoProject}/${repoName}"],
                extensions: extensions,
                 userRemoteConfigs: [remoteConfig]]
        // Clean it
        sh '''  git clean -dxff
                git reset --hard -q'''
        verifyPullRequestTargetRef()
    }
}

def setupGo() {
    runInitCmds()

    def agentLbl = agentLabel() // This is a _String_
    def artifactoryLoc = GO_LIBARIES.get("${agentLbl}") // This must be in "" because the Map is GStrings
    def junitLibLoc = GO_JUNIT_LIBARIES.get("${agentLbl}") // This must be in "" because the Map is GStrings
    def isWindows = WINDOWS_LABEL.equals(agentLbl) // This must be outside of "" because it's String.equals()

    println "Downloading for ${agentLabel()} from ${artifactoryLoc} and ${junitLibLoc}"
    sh "curl -k -s ${artifactoryLoc} --output go-lib.${isWindows ? 'zip' : 'tar.gz'}"
    sh "curl -k -s ${junitLibLoc} --output go-junit.${isWindows ? 'zip' : 'tar.gz'}"
    if (isWindows) {
        sh '7z x go-lib.zip -y'
        sh '7z x go-junit.zip -y'
    } else {
        sh 'tar -xf go-lib.tar.gz'
        sh 'tar -xf go-junit.tar.gz'
    }
    println "Go install at ${goBinLoc()}"
    println "Go Junit Report install at ${goJunitBinLoc()}"
}

def loadBuildFolders() {
    println "loadBuildFolders pwd: ${pwd()}"
    BUILD_FOLDERS = [
        'gh_slt/projects/slt_cli' : 'slt',
        'gh_slt/projects/slt_utils' : 'slt_utils'
    ]
    dir('projects/slt_engines') {
        findFiles()
            .findAll { it.directory }
            .each {
                dir(it.name) {
                    if (fileExists('main.go')) {
                        BUILD_FOLDERS.put("gh_slt/projects/slt_engines/${it.name}", "${it.name}")
                    }
                }
            }
    }
    println "Build Folders: ${BUILD_FOLDERS}"
}

def loadTestFolders() {
    println "loadTestFolders pwd: ${pwd()}"
    TEST_FOLDERS = [ 'gh_slt/projects/slt_cli' : 'slt', 'gh_slt/projects/slt_libs' : 'libs', 'gh_slt/projects/slt_core' : 'core', 'gh_slt/projects/slt_utils' : 'utils', 'gh_slt/projects/slt_web_server' : 'web_server', 'gh_slt/projects/wing' : 'wing' ]
    dir('projects/slt_engines') {
        findFiles()
            .findAll { it.directory }
            .each {
                TEST_FOLDERS.put("gh_slt/projects/slt_engines/${it.name}", "${it.name}")
            }
    }
    println "Test Folders: ${TEST_FOLDERS}"
}

def readBuildProperty(prop) {
    if (fileExists('build.properties')) {
        def buildProps = readProperties(file: 'build.properties')
        return buildProps[prop]
    }
    return null
}

def shouldSign() {
    if (FORCE_SIGN) {
        return true
    } else if (isMacNode()) {
        return true
    } else if (isWinNode()) {
        return BRANCH_NAME.startsWith('production/')
    }
    return false
}

def signFile(name) {
    if (shouldSign()) {
        withCredentials([usernamePassword(credentialsId: 'buildsls_password', passwordVariable: 'SL_PASSWORD', usernameVariable: 'SL_USERNAME')]) {
            signUtils.signFile([:], "${name}")
            signUtils.verifySignature("${name}")
        }
    }
}

def buildSlt() {
    environmentVariables(useXvfb: false, agentLabel(), {
        runInitCmds()
        def GO_BIN = goBinLoc()

        def fileToPublish = ''
        dir('gh_slt/projects') {
            def buildVersion = readBuildProperty('build.verison')
            if (buildVersion != null) {
                SLT_VERSION = "${buildVersion}-${BUILD_NUMBER}"
            }
        }
        println "buildSlt: ${GO_BIN}; agentLabel: ${agentLabel()}; SLT version: ${SLT_VERSION}"

        BUILD_FOLDERS.each { path, name ->
            dir("${path}") {
                println "Building ${name}, ${path}..."
                if ('slt'.equalsIgnoreCase("${name}")) {
                    if (isMacNode()) {
                        // Support Universal apps on Mac
                        sh label: "Building ${name} AMD64", script: "GOOS=darwin GOARCH=amd64 ${GO_BIN} build -o output/${agentLabel()}/${name}_amd64 -buildvcs=false -ldflags \"-X slt/slt_cli/cmd.sltVersion=${SLT_VERSION}\""
                        sh label: "Building ${name} ARM64", script: "GOOS=darwin GOARCH=arm64 ${GO_BIN} build -o output/${agentLabel()}/${name}_arm64 -buildvcs=false -ldflags \"-X slt/slt_cli/cmd.sltVersion=${SLT_VERSION}\""
                        // Now integrate them
                        dir("output/${agentLabel()}") {
                            signFile("${name}_amd64")
                            signFile("${name}_arm64")
                            sh label: 'Creating Universal Binary', script: "lipo -create -output ${name} ${name}_amd64 ${name}_arm64"
                            signFile(name)
                        }
                    } else if (isLinuxNode()) {
                        sh label: "Building ${name} AMD64", script: "GOOS=linux GOARCH=amd64 ${GO_BIN} build -o output/${agentLabel()}/${name}_amd64 -buildvcs=false -ldflags \"-X slt/slt_cli/cmd.sltVersion=${SLT_VERSION}\""
                        sh label: "Building ${name} ARM64", script: "GOOS=linux GOARCH=arm64 ${GO_BIN} build -o output/${agentLabel()}/${name}_arm64 -buildvcs=false -ldflags \"-X slt/slt_cli/cmd.sltVersion=${SLT_VERSION}\""
                    } else if (isWinNode()) {
                        sh label: "Building ${name}", script: "${GO_BIN} build -o output/${agentLabel()}/${name}.exe -buildvcs=false -ldflags \"-X slt/slt_cli/cmd.sltVersion=${SLT_VERSION}\""
                        dir("output/${agentLabel()}") {
                            signFile("${name}.exe")
                        }
                    } else {
                        println "unsupported node: ${agentLabel()}."
                    }
                    println 'Creating zip archive for slt cli'
                    dir("output/${agentLabel()}") {
                        if (isMacNode()) {
                            sh "mv ${name} ${name}_darwin_x64"
                            sh "mv ${name}_amd64 ${name}"
                            sh label: "Mac: Creating Archive for ${name}_amd64", script: "zip ${name}-cli_darwin_amd64.zip ${name}"
                            sh "mv ${name} ${name}_amd64"

                            sh "mv ${name}_arm64 ${name}"
                            sh label: "Mac: Creating Archive for ${name}_arm64", script: "zip ${name}-cli_darwin_arm64.zip ${name}"

                            sh "mv ${name} ${name}_arm64"

                            fileToPublish = "${name}_macos"
                            lock('FILES_TO_PUBLISH') {
                                FILES_TO_PUBLISH << "${fileToPublish}"
                                println "slt_cli MacOS FILES_TO_PUBLISH << ${fileToPublish}"
                            }

                            stash name: "${fileToPublish}", includes: '*.zip'
                        } else if (isLinuxNode()) {
                            sh "mv ${name}_amd64 ${name}"
                            sh label: "Linux: creating Archive for ${name} x86_64", script: "zip ${name}-cli_linux_amd64.zip ${name}"
                            sh "mv ${name} ${name}_amd64"
                            sh "mv ${name}_arm64 ${name}"
                            sh label: "Linux: creating Archive for ${name} arm64", script: "zip ${name}-cli_linux_arm64.zip ${name}"
                            sh "mv ${name} ${name}_arm64"

                            fileToPublish = "${name}_linux"
                            lock('FILES_TO_PUBLISH') {
                                FILES_TO_PUBLISH << "${fileToPublish}"
                                println "slt_cli Linux FILES_TO_PUBLISH << ${fileToPublish}"
                            }
                            stash name: "${fileToPublish}", includes: '*.zip'
                        } else if (isWinNode()) {
                            sh label: "Windows: creating Archive for ${name}.exe", script: "7z -y -tzip a ${name}-cli_windows_amd64.zip ${name}.exe"

                            fileToPublish = "${name}_windows"
                            lock('FILES_TO_PUBLISH') {
                                FILES_TO_PUBLISH << "${fileToPublish}"
                                println "slt_cli Windows FILES_TO_PUBLISH << ${fileToPublish}"
                            }
                            stash name: "${fileToPublish}", includes: '*.zip'
                        } else {
                            println "unsupported node: ${agentLabel()}"
                        }
                    }
                } else if ('slt_utils'.equalsIgnoreCase("${name}") && isLinuxNode()) {
                    sh label: "Building ${name}", script: "${GO_BIN} build -o output/${agentLabel()}/slt_sites_utility -buildvcs=false"
                    dir("output/${agentLabel()}") {
                        stash name: 'slt_utils', includes: 'slt_sites_utility'
                        lock('FILES_TO_PUBLISH') {
                            FILES_TO_PUBLISH << 'slt_utils'
                            println 'slt_utils Linux FILES_TO_PUBLISH << slt_utils'
                        }
                    }
                } else if ('conan_engine'.equalsIgnoreCase("${name}")) {
                    def conanCfgFilesTimestamp = createConanConfigFilesTimestamp()
                    if (isMacNode()) {
                        sh label: "Building ${name} AMD64", script: "GOOS=darwin GOARCH=amd64 ${GO_BIN} build -o output/${agentLabel()}/${name}_amd64 -buildvcs=false -ldflags \"-X slt/slt_engines/conan_engine/cmd.version=${SLT_VERSION} -X slt/slt_engines/conan_engine/cmd.conanConfigFilesTimestamp=${conanCfgFilesTimestamp}\""
                        sh label: "Building ${name} ARM64", script: "GOOS=darwin GOARCH=arm64 ${GO_BIN} build -o output/${agentLabel()}/${name}_arm64 -buildvcs=false -ldflags \"-X slt/slt_engines/conan_engine/cmd.version=${SLT_VERSION} -X slt/slt_engines/conan_engine/cmd.conanConfigFilesTimestamp=${conanCfgFilesTimestamp}\""
                        // Now integrate them
                        dir("output/${agentLabel()}") {
                            sh label: 'Creating Universal Binary', script: "lipo -create -output ${name} ${name}_amd64 ${name}_arm64"
                            signFile(name)
                        }
                    } else if (isLinuxNode()) {
                        sh label: "Building ${name} AMD64", script: "GOOS=linux GOARCH=amd64 ${GO_BIN} build -o output/${agentLabel()}/${name}_amd64 -buildvcs=false -ldflags \"-X slt/slt_engines/conan_engine/cmd.version=${SLT_VERSION} -X slt/slt_engines/conan_engine/cmd.conanConfigFilesTimestamp=${conanCfgFilesTimestamp}\""
                        sh label: "Building ${name} ARM64", script: "GOOS=linux GOARCH=arm64 ${GO_BIN} build -o output/${agentLabel()}/${name}_arm64 -buildvcs=false -ldflags \"-X slt/slt_engines/conan_engine/cmd.version=${SLT_VERSION} -X slt/slt_engines/conan_engine/cmd.conanConfigFilesTimestamp=${conanCfgFilesTimestamp}\""
                    } else if (isWinNode()) {
                        sh label: "Building ${name}", script: "${GO_BIN} build -o output/${agentLabel()}/${name}.exe -buildvcs=false -ldflags \"-X slt/slt_engines/conan_engine/cmd.version=${SLT_VERSION} -X slt/slt_engines/conan_engine/cmd.conanConfigFilesTimestamp=${conanCfgFilesTimestamp}\""
                        dir("output/${agentLabel()}") {
                            signFile("${name}.exe")
                        }
                    } else {
                        println "unsupported node: ${agentLabel()}"
                    }

                    println 'Creating ZIP Archive with conan_engine and conan installation'
                    def conanArtifactoryServerUri = 'artifactory/studio-generic-development/buildtools/conan'
                    def conanArtifactoryUrl = "https://artifactory-local.silabs.net/${conanArtifactoryServerUri}"
                    def conanResourcesDir = "${WORKSPACE}/${name}_${agentLabel()}"
                    def conanEngineExeDestName = "${name}"

                    if (isWinNode()) {
                        // set windows values
                        conanResourcesDir = conanResourcesDir.replace('\\', '/')
                        handleConanEngineBuild("${name}.exe", "${name}.exe", 'conan-2.35.0-windows-x86_64.zip',
                            "${name}_windows_amd64.zip", conanArtifactoryUrl, conanResourcesDir, conanCfgFilesTimestamp)
                    } else if (isLinuxNode()) {
                        // set linux x86_64 values
                        handleConanEngineBuild("${name}_amd64", conanEngineExeDestName, 'conan-2.35.0-linux-x86_64.tgz',
                            "${name}_linux_amd64.zip", conanArtifactoryUrl, conanResourcesDir, conanCfgFilesTimestamp)
                        // set linux arm64 values
                        handleConanEngineBuild("${name}_arm64", conanEngineExeDestName, 'conan-2.35.0-linux-aarch64.tgz',
                            "${name}_linux_arm64.zip", conanArtifactoryUrl, conanResourcesDir, conanCfgFilesTimestamp)
                    } else if (isMacNode()) {
                        // set MacOS x86_64 values
                        handleConanEngineBuild("${name}_amd64", conanEngineExeDestName, 'conan-2.35.0-macos-x86_64.tgz',
                            "${name}_darwin_amd64.zip", conanArtifactoryUrl, conanResourcesDir, conanCfgFilesTimestamp)
                        // set MacOS arm64 values
                        handleConanEngineBuild("${name}_arm64", conanEngineExeDestName, 'conan-2.35.0-macos-arm64.tgz',
                            "${name}_darwin_arm64.zip", conanArtifactoryUrl, conanResourcesDir, conanCfgFilesTimestamp)
                    }
                    dir("output/${agentLabel()}") {
                        def stashName = "conan_${agentLabel()}"
                        stash name: stashName, includes: '*.zip'
                        lock('FILES_TO_PUBLISH') {
                            FILES_TO_PUBLISH << stashName
                            println "conan_engine FILES_TO_PUBLISH ${agentLabel()} << ${stashName}"
                        }
                    }
                } else {
                    if (isMacNode()) {
                        sh label: "Building ${name} AMD64", script: "GOOS=darwin GOARCH=amd64 ${GO_BIN} build -o output/${agentLabel()}/${name}_amd64 -buildvcs=false"
                        sh label: "Building ${name} ARM64", script: "GOOS=darwin GOARCH=arm64 ${GO_BIN} build -o output/${agentLabel()}/${name}_arm64 -buildvcs=false"
                        // Now integrate them
                        dir("output/${agentLabel()}") {
                            sh label: 'Creating Universal Binary', script: "lipo -create -output ${name} ${name}_amd64 ${name}_arm64"
                        }
                    } else if (isLinuxNode()) {
                        sh label: "Building ${name} AMD64", script: "GOOS=linux GOARCH=amd64 ${GO_BIN} build -o output/${agentLabel()}/${name}_amd64 -buildvcs=false"
                        sh label: "Building ${name} ARM64", script: "GOOS=linux GOARCH=arm64 ${GO_BIN} build -o output/${agentLabel()}/${name}_arm64 -buildvcs=false"
                    } else if (isWinNode()) {
                        sh label: "Building ${name}", script: "${GO_BIN} build -o output/${agentLabel()}/${name}.exe -buildvcs=false"
                    } else {
                        println "unsupported node: ${agentLabel()}"
                    }
                }
            }
        }
    })
}

def handleConanEngineBuild(conanEngineExeSrcName, conanEngineExeDestName, conanInstallArchiveName,
    conanArchiveName, conanArtifactoryUrl, conanResourcesDir, conanCfgFilesTimestamp) {
    if (fileExists("${conanResourcesDir}")) {
        sh label: 'Delete Previous Conan Resources Dir', script: "rm -rf ${conanResourcesDir}"
    }
    sh label: 'Create Conan Resources Dir', script: "mkdir ${conanResourcesDir}"
    sh label: 'Copy Conan Engine to Resources Dir', script: "cp output/${agentLabel()}/${conanEngineExeSrcName} ${conanResourcesDir}/${conanEngineExeDestName}"

    // add resources for configuring conan home directory to ${conanResourcesDir},
    // so that they are included in ConanEngine archive
    sh label: 'Copy conan_engine.json', script: "cp conan_engine.json ${conanResourcesDir}"

    createConanConfigZipFromRepo("${conanResourcesDir}", "${conanCfgFilesTimestamp}")

    def zipLocPath = createConanArchive("${conanResourcesDir}", "${conanArchiveName}", "${conanArtifactoryUrl}", "${conanInstallArchiveName}")
    sh label: 'Copy Conan ZIP Archive to Output Dir', script: "cp ${zipLocPath} output/${agentLabel()}"
    sh label: 'Copy Conan SHA256 file to Output Dir', script: "cp ${zipLocPath}.sha256 output/${agentLabel()}"
    if (isWinNode()) {
        sleep(time:10, unit:'SECONDS')
    }
    sh label: 'Delete Conan Resources', script: "rm -rf ${conanResourcesDir}"
}

/*
Create timestamp for conan config files

@return string with current date & time formatted as 
YearMonthDayHourMinSecMicrosec
*/
def createConanConfigFilesTimestamp() {
    // create timestamp
    def now = new Date()
    def timestampFormat = "yyyyMMddHHmmssSSSSSSSSS"
    def dateFormat = new SimpleDateFormat(timestampFormat)
    def conanCfgFileTimestamp = dateFormat.format(now)
    sh label:"Create timestamp files for conan config files.", script: "echo Timestamp: ${conanCfgFileTimestamp}"
    return conanCfgFileTimestamp
}

/*
Create ZIP from the slt-conan-config directory in the SLT repository. Then
copy ZIP to directory with conan resources. NB: each conan config file 
in ZIP will have a corresponding .timestamp file.

@param conanResourcesDir - directory with conan resources
*/
def createConanConfigZipFromRepo(conanResourcesDir, conanCfgFileTimestamp){
    
    // get path to config directory in the SLT repository
    def conanConfigRepo = "${WORKSPACE}/gh_slt/projects/slt-conan-config"
    def pathSep = "/"
    if (isWinNode()) {
        conanConfigRepo = "${WORKSPACE}\\gh_slt\\projects\\slt-conan-config"
        pathSep = "\\"
    }
    
    dir("${conanConfigRepo}") {
        // create timestamp files for each conan config file
        if (isWinNode()) {
            def winCfgFiles = findFiles(glob: '**')
            for (int i = 0; i < winCfgFiles.size(); i++) {
                def winCfgFile = winCfgFiles[i]
                echo "Processing file: ${winCfgFile.path}"
                if (!winCfgFile.directory) {
                    writeFile(file: "${conanConfigRepo}${pathSep}${winCfgFile.path}.timestamp", text: "${conanCfgFileTimestamp}")
                }
            }
        } else {
            sh label: "Create config timestamp file", script: "find . -type f -exec sh -c 'for f; do touch \"\${f}.timestamp\"; done' _ {} +"
            sh label: "Write timestamp to config timestamp file", script: "find . -type f -name '*.timestamp' -exec sh -c \'echo ${conanCfgFileTimestamp} >\"{}\"\' \\;"
        }
    }
    
    // create ZIP with conan config files
    zip zipFile: 'slt-conan-config.zip', dir: "${conanConfigRepo}", overwrite: true, exclude: ".*, extensions/plugins/**"
    sh label: 'Copy slt-conan-config.zip to conan resources dir', script: "cp slt-conan-config.zip ${conanResourcesDir}"  
    
}

/*
Create ZIP archive that contains SLT conan engine and conan installation.
SLT engine manager will use ZIP archive to install conan engine and conan
installation, so it can install resources from conan repositories.

@param conanResourcesDir directory with conan engine exectuable and conan
installation, which will be used to create ZIP archive
@param conanArchiveName name of ZIP archive with conan engine exectuable
and conan installation
@param conanArtifactoryUrl URL to directory with conan installation archives
@param conanInstallArchiveName name of archive with Conan installation
@return path to ZIP archive
*/
def createConanArchive(conanResourcesDir, conanArchiveName, conanArtifactoryUrl, conanInstallArchiveName) {
    dir("${conanResourcesDir}") {
        sh label: 'Download Conan Installation Archive', script: "wget ${conanArtifactoryUrl}/${conanInstallArchiveName}"

        if (isLinuxNode() || isMacNode()) {
            sh label: 'Extract Conan Installation Archive Contents', script: "tar xvf ${conanInstallArchiveName}"
            sh label: 'Rename Conan Installation Bin Dir to Conan Dir', script: 'mv bin conan'
        } else {
            sh label: 'Extract Conan Installation Archive Contents', script: "7z x ${conanInstallArchiveName} -oconan"
        }

        sh label: 'Delete Install Archive to not include in ZIP archive', script: "rm -f ${conanInstallArchiveName}"

        if (isLinuxNode() || isMacNode()) {
            sh label: 'Set execute permission on Conan Engine exe', script: 'chmod 755 ./conan_engine'
            sh label: 'Set execute permissions on Conan app', script: 'chmod -R 755 ./conan/'
            sh label: 'Create Archive with Conan Engine and Conan', script: "zip -r ${conanArchiveName} ./"
        } else {
            sh label: 'Create Archive with Conan Engine and Conan', script: "7z a -tzip -y ${conanArchiveName} *"
            sh label: 'List Archive contents', script: "7z l ${conanArchiveName}"
        }
        def sha256hash = sha256 file: "${conanArchiveName}"
        sh label: 'Create Archive SHA256 File', script: "echo ${sha256hash} > ${conanArchiveName}.sha256"
    }

    return "${conanResourcesDir}/${conanArchiveName}".replace('\\', '/')
}

def testSlt() {
    environmentVariables(useXvfb: false, agentLabel(), {
        runInitCmds()
        def GO_BIN = goBinLoc()
        def JUNIT_BIN = goJunitBinLoc()

        // Wipe shared Go test fixtures before the module test matrix.
        sh 'rm -rf gh_slt/projects/target/test_data'

        TEST_FOLDERS.each { path, name ->
            dir("${path}") {
                //sh label: "testSlt Testing ${agentLabel()}, ${name}, ${path}", script: "${GO_BIN} test ./... -coverprofile ${COVERAGE_FILE} -v"
                def scriptCmd = "${GO_BIN} test -p 1 ./... -coverprofile ${COVERAGE_FILE} 2>&1 -json | ${JUNIT_BIN} -parser gojson -set-exit-code"
                def exitcode = 0
                if (isMacNode()) {
                    // go test -v 2>&1 ./... | go-junit-report -set-exit-code > report.xml
                    exitcode = sh label: "testSlt Testing ${agentLabel()}, ${name}, ${path}", script: "${scriptCmd} > ${UNIT_TEST_LOG_MAC}", returnStatus: true
                    sh "cp -f ${UNIT_TEST_LOG_MAC} ${UNIT_TEST_PATH}"
                } else if (isLinuxNode()) {
                    exitcode = sh label: "testSlt Testing ${agentLabel()}, ${name}, ${path}", script: "${scriptCmd} > ${UNIT_TEST_LOG_LINUX}", returnStatus: true
                    sh "cp -f ${UNIT_TEST_LOG_LINUX} ${UNIT_TEST_PATH}"
                } else {
                    exitcode = sh label: "testSlt Testing ${agentLabel()}, ${name}, ${path}", script: "${scriptCmd} > ${UNIT_TEST_LOG_WIN}", returnStatus: true
                    sh "cp -f ${UNIT_TEST_LOG_WIN} ${UNIT_TEST_PATH}"
                }
                junit skipPublishingChecks: true, allowEmptyResults: true, testResults: "${UNIT_TEST_PATH}"
                // Set the build to unstable if the unit test result is not 0
                if (exitcode != 0) {
                    unstable(message: 'Test failures')
                }
            }
        }
    })
}

def archiveBuiltContent() {
    // Archive the test results
    // TODO: Handle unit test results
    // junit skipPublishingChecks: true, testResults: JUNIT_PATH
    // Archive the executables
    BUILD_FOLDERS.each { path, name ->
        dir("${path}/output") {
            archiveArtifacts artifacts: '*/*', fingerprint: true, allowEmptyArchive: false
        }
    }

    // Archive and stash the code coverage content
    archiveArtifacts artifacts: "**/${COVERAGE_FILE},**/${UNIT_TEST_PATH}", fingerprint: true, allowEmptyArchive: true
    stash name: "${agentLabel()}-coverage", includes: "**/${COVERAGE_FILE},**/${UNIT_TEST_PATH}"
}

def runSltSanityTest() {
    timeout(time: 90, unit: 'MINUTES') {
        runInitCmds()
        unstash 'slt_linux'
        unstash "conan_${LINUX_LABEL}"
        sh 'rm -rf sanity-slt-bin slt-sanity-home'
        sh 'mkdir -p sanity-slt-bin slt-sanity-home'
        sh 'unzip -o slt-cli_linux_amd64.zip -d sanity-slt-bin'
        sh 'chmod +x sanity-slt-bin/slt'
        def sltBin = "${pwd()}/sanity-slt-bin/slt"
        def sanityHome = "${WORKSPACE}/slt-sanity-home"
        def conanEngineDir = "${sanityHome}/.silabs/slt/engines/conan"
        sh "mkdir -p '${conanEngineDir}'"
        sh "unzip -o conan_engine_linux_amd64.zip -d '${conanEngineDir}'"
        sh """
            chmod +x '${conanEngineDir}/conan_engine'
            if [ -d '${conanEngineDir}/conan' ]; then chmod -R a+X '${conanEngineDir}/conan'; fi
            test -f '${conanEngineDir}/conan_engine.json'
            ls -la '${conanEngineDir}'
        """
        withEnv(["HOME=${sanityHome}"]) {
            def conanVer = sh(
                returnStdout: true,
                script: "'${conanEngineDir}/conan_engine' --version 2>/dev/null | sed -n 's/^version: //p' | tail -n1"
            ).trim()
            if (!conanVer?.trim()) {
                error('Could not parse conan_engine version; engine may not be installed correctly')
            }
            writeFile file: "${sanityHome}/.silabs/slt/local.json", text: """[
  {
    "id": "conan",
    "installerType": "archive",
    "version": "${conanVer}",
    "path": "${conanEngineDir}",
    "hidden": true
  }
]
"""
            def sltVer = sh(
                returnStdout: true,
                script: "'${sltBin}' --version 2>/dev/null | sed -n 's/^SLT version: //p' | tail -n1"
            ).trim()
            echo "SLT version: ${sltVer}"
            echo "conan_engine version: ${conanVer}"
            if (!sltVer?.trim()) {
                error('Could not parse SLT version from slt --version')
            }
            if (sltVer != conanVer) {
                error("SLT version (${sltVer}) does not match conan_engine version (${conanVer})")
            }
            sh "mkdir -p '${sanityHome}/Desktop'"
            sh "ls -la '${sanityHome}/.silabs/slt' && cat '${sanityHome}/.silabs/slt/local.json'"
            dir('projects/slt_cli/docs/sanity') {
                def exitcode = sh(
                    label: 'SLT sanity test (test_slt.sh)',
                    script: """
                        export HOME='${sanityHome}'
                        bash test_slt.sh -s '${sltBin}' --home '${sanityHome}' --junit sanity-report.xml
                    """,
                    returnStatus: true
                )
                junit skipPublishingChecks: true, allowEmptyResults: true, testResults: 'sanity-report.xml'
                archiveArtifacts artifacts: 'sanity-report.xml', allowEmptyArchive: true, fingerprint: true
                if (exitcode != 0) {
                    error("SLT Sanity failed with exit code ${exitcode}; failing the build")
                }
            }
        }
    }
}

def needsExplicitSourceBranch() {
    // This is a PR so no need
    if (env.CHANGE_TARGET) {
        return false
    }
    // We don't need a source for the release or primary branch
    if ('rel'.equals(env.BRANCH_NAME) || SONAR_PRIMARY_BRANCH.equals(env.BRANCH_NAME)) {
        return false
    }
    return true
}

def publishFrontendCoverage() {
    withEnv(envVars.setEnv() + ["scannerHome=${ tool 'SonarQubeScanner' }"])
    {
        /* Publish coverage runs against the default GitHub checkout in the
         * job folder, unlike the gh_slt checkout used by the build stages.
         * The GitHub tree lives under projects/, so the frontend base dir is
         * projects/slt_gui. The TypeScript program must use that tsconfig.
         * If this sensor does not finish, publishCoverage() never runs. */
        runInitCmds()
        def workspaceDir = pwd().replace('\\', '/')
        def tsconfig = "${workspaceDir}/projects/slt_gui/tsconfig.json"

        dir('projects') {
            def sourceBranch = needsExplicitSourceBranch() ? "-Dsonar.newCode.referenceBranch=${SONAR_PRIMARY_BRANCH}" : ''
            withSonarQubeEnv('sonarqube') {
                sh 'pwd'
                sh 'ls -al'
                sh "java -Djava.awt.headless=true -cp ${scannerHome}/lib/${SONAR_JAR} " +
                    "-Dscanner.home=${scannerHome} -Dproject.home=./slt_gui/ org.sonarsource.scanner.cli.Main " +
                    '-Dproject.settings=./slt_gui/sonar-project.properties ' +
                    "-Dsonar.typescript.tsconfigPaths=${tsconfig} " +
                    "${sourceBranch} "
            }
            timeout(time: 10, unit: 'MINUTES') {
                def qg = waitForQualityGate()
                if (qg.status != 'OK') {
                    echo "Quality gate failed with status ${qg.status}"
                    error("Sonarqube quality gate failed with ${qg.status}")
                }
            }
        }
    }
}

def publishCoverage() {
    withEnv(envVars.setEnv() + ["scannerHome=${ tool 'SonarQubeScanner' }"])
    {
        /* Publish coverage runs against the default GitHub checkout in the
         * job folder, unlike the gh_slt checkout used by the build stages.
         * Go lives on the build agents. Install it here too so the sensor can
         * resolve modules from projects/go.work. */
        runInitCmds()
        setupGo()
        def goBinDir = "${pwd()}/go/bin".replace('\\', '/')

        withEnv(["PATH+GO=${goBinDir}"]) {
            dir('projects') {
                sh "ls -al"
                sh "pwd"
                sh 'command -v go && go version'
                // Unstash for every machine that we build for. The stash retains
                // its checkout path below each node:
                // build/coverage/<node>/gh_slt/projects/<module>/coverage.txt
                // build/coverage/<node>/gh_slt/projects/<module>/test-report.xml
                def coverageRoot = 'build/coverage'
                println "coverageRoot ${coverageRoot}"
                SUPPORTED_MACHINES.each {
                    dir("${coverageRoot}/${it}") {
                        unstash "${it}-coverage"
                        sh 'ls -al'
                    }
                }

                def coverageFolder = "${coverageRoot}/*/**"
                def coverageFiles = findFiles(glob: "${coverageFolder}/${COVERAGE_FILE}")
                def testReports = findFiles(glob: "${coverageFolder}/${UNIT_TEST_PATH}")

                println "coverageFolder ${coverageFolder}"
                println "coverageFiles ${coverageFiles}"
                println "testReports ${testReports}"

                if (coverageFiles && coverageFiles.length > 0) {
                    def coveragePaths = coverageFiles.collect { it.path }.findAll { it.contains('gh_slt/projects/') }
                    def testReportPaths = testReports.collect { it.path }.findAll { it.contains('gh_slt/projects/') }
                    if (!coveragePaths) {
                        error("Go coverage reports were not under build/coverage/<node>/gh_slt/projects/<module>/${COVERAGE_FILE}. Found: ${coverageFiles}")
                    }

                    def coverageFileList = coveragePaths.join(',')
                    def testReportsList = testReportPaths.join(',')

                    println "coverageFileList ${coverageFileList}"

                    // Check if we need the source branch definition
                    def sourceBranch = needsExplicitSourceBranch() ? "-Dsonar.newCode.referenceBranch=${SONAR_PRIMARY_BRANCH}" : ''
                    withSonarQubeEnv('sonarqube') {
                        sh 'pwd'
                        sh 'ls -al'
                        sh "java -Djava.awt.headless=true -cp ${scannerHome}/lib/${SONAR_JAR} " +
                            "-Dscanner.home=${scannerHome} -Dproject.home=. org.sonarsource.scanner.cli.Main " +
                            '-Dproject.settings=./sonar-project.properties ' +
                            '-Dsonar.projectBaseDir=. ' +
                            "${sourceBranch} " +
                            // Go specific properties. Paths are relative to projects/.
                            "-Dsonar.go.coverage.reportPaths=${coverageFileList} " +
                            "-Dsonar.go.tests.reportPaths=${testReportsList} "
                    }
                    timeout(time: 10, unit: 'MINUTES') {
                        def qg = waitForQualityGate()
                        if (qg.status != 'OK') {
                            echo "Quality gate failed with status ${qg.status}"
                            error("Sonarqube quality gate failed with ${qg.status}")
                        }
                    }
                }
            }
        }
    }
}

def publishToArtifactory() {
    println "publishToArtifactory BRANCH_NAME: ${BRANCH_NAME}, os: ${agentLabel()}"
    if ("${BRANCH_NAME}" == 'main' || "${BRANCH_NAME}".contains("production/") || "${BRANCH_NAME}".startsWith("feature/") || env.CHANGE_ID?.trim()) {
        def cbsPipeline = new BaseCbsPipeline(this)
        // Unstash only build artifacts into a clean staging directory so
        // projects/ test data, sanity installs, and module caches are excluded.
        def publishDir = "${WORKSPACE}/publish-artifacts"
        sh "rm -rf '${publishDir}' && mkdir -p '${publishDir}'"
        dir(publishDir) {
            FILES_TO_PUBLISH.each { name ->
                println "publishToArtifactory unstashing ${name}"
                unstash "${name}"
            }

            sh 'ls -al'
            sh label: 'Set execute permission slt_sites_utility', script: 'chmod 755 ./slt_sites_utility'

            def zipFiles = findFiles(glob: '*.zip')
            if (zipFiles.length == 0) {
                error('publishToArtifactory found no stashed *.zip artifacts to publish')
            }
            zipFiles.each { zipFile ->
                println "publishToArtifactory publishing: ${zipFile}"
                cbsPipeline.publishFileToArtifactory(
                    "${zipFile}",
                    "studio-generic-development/slt/${BRANCH_NAME}/${SLT_VERSION}/",
                    "${BUILD_NUMBER}",
                    "${BRANCH_NAME}"
                )
            }

            if ("${BRANCH_NAME}" == 'main' && currentBuild.currentResult == 'SUCCESS') {
                def latestCliFiles = findFiles(glob: 'slt-cli_*.zip')
                if (latestCliFiles.length == 0) {
                    error('publishToArtifactory found no slt-cli_*.zip artifacts for slt/latest')
                }
                latestCliFiles.each { cliFile ->
                    println "publishToArtifactory publishing latest CLI: ${cliFile}"
                    cbsPipeline.publishFileToArtifactory(
                        "${cliFile}",
                        'studio-generic-development/slt/latest/',
                        "${BUILD_NUMBER}",
                        "${BRANCH_NAME}"
                    )
                }
            } else {
                println "Skipping slt/latest publish for BRANCH_NAME=${BRANCH_NAME}, result=${currentBuild.currentResult}"
            }

            def siteQualifier = "${BRANCH_NAME}".contains("production/rel")?"":"${BRANCH_NAME}-".replaceAll('/', '-')
            withCredentials([usernamePassword(credentialsId: 'buildsls_artifactory_token', passwordVariable: 'SL_PASSWORD', usernameVariable: 'SL_USERNAME')]) {
                println "publishToArtifactory for ${BRANCH_NAME} preparing to run slt_sites_utility"
                def output = sh(returnStdout: true, script: "./slt_sites_utility generate --user $SL_USERNAME --token $SL_PASSWORD --pattern studio-generic-development/slt/$BRANCH_NAME/*.zip --site slt-${siteQualifier}site.json")
                println "slt_utils result: ${output}"
                if (!output.contains('error')) {
                    println "publishToArtifactory publishing: slt-${siteQualifier}site.json"
                    cbsPipeline.publishFileToArtifactory(
                        "slt-${siteQualifier}site.json",
                        'studio-generic-development/slt/',
                        "${BUILD_NUMBER}",
                        "${BRANCH_NAME}"
                    )
                } else {
                    error("site.json preparation failed with ${output}")
                }
            }
        }
    } else {
        println "Skipping artifactory publish for BRANCH_NAME: ${BRANCH_NAME}"
    }
}

def runCloneBuildTest() {
    stage('Clone Repos') {
        def buildBranch = env.CHANGE_BRANCH ?: env.BRANCH_NAME
        try {
            cloneBuildRepos('gh_slt', 'slt', buildBranch)
        } catch(Exception e) {
            echo "Failed to clone 'gh_slt slt': ${e.message}"
            cloneBuildRepos('gh_slt', 'slt', buildBranch)
        }
    }
    stage('Unstash Frontend') {
        dir('gh_slt/projects/slt_web_server/daemon') {
            unstash 'frontend'
        }
    }
    stage('Setup Go Install') {
        setupGo()
    }
    stage('Build') {
        buildSlt()
    }
    stage('Test') {
        try {
            testSlt()
        }
        finally {
            archiveBuiltContent()
            cleanWs()
        }
    }
}

pipeline {
    agent { label LINUX_LABEL }
    environment {
        GO_BIN = 'go/bin/'
        SBS = 'studio_build/sbs' // Hack for environmentVariables setup
    }
    stages {
        stage('Setup') {
            steps {
                runInitCmds()
                checkoutPullRequestRefs('slt')
                loadBuildFolders()
                loadTestFolders()
            }
        }
        stage('Build and test Frontend') {
            environment {
                // needed for npm to avoid EACCES: permission denied
                HOME = '.'
            }
            steps {
                dir('projects/slt_gui') {
                  withEnv(envVars.setEnv() + ["NVM_DIR=${LINUX_NVM_DIR}"]) {
                    sh '''#!/bin/bash
                        . $NVM_DIR/nvm.sh
                        nvm --verison
                        nvm install 22.12.0
                        nvm use 22.12.0
                        node --version
                        npm ci
                        npm run build
                    '''
                    script {
                        def exitcode = sh label: 'testing Simplicity Installer frontend', script: '. $NVM_DIR/nvm.sh;nvm use 22.12.0;npm run test:unit:ci', returnStatus: true
                        junit skipPublishingChecks: true, allowEmptyResults: false, testResults: 'junit-report.xml'
                        // Set the build to unstable if the unit test result is not 0
                        if (exitcode != 0) {
                            unstable(message: 'Test failures')
                        }
                    }
                  }
                }
                dir('projects/slt_web_server/daemon') {
                    stash includes: 'public/**/*', name: 'frontend'
                }
            }
        }
        stage('Clone, Build, and Test') {
            parallel {
                stage('Linux') {
                    agent { label LINUX_LABEL }
                    options { skipDefaultCheckout() }
                    steps {
                        script {
                            runCloneBuildTest()
                        }
                    }
                }
                stage('Windows') {
                    agent { label WINDOWS_LABEL }
                    options { skipDefaultCheckout() }
                    steps {
                        script {
                            runCloneBuildTest()
                        }
                    }
                }
                stage('MacOSX') {
                    agent { label MAC_LABEL }
                    options { skipDefaultCheckout() }
                    steps {
                        script {
                            runCloneBuildTest()
                        }
                    }
                }
            }
        }
        stage('Post Build') {
            parallel {
                // stage('SLT Sanity') {
                //     steps {
                //         script {
                //             runSltSanityTest()
                //         }
                //     }
                // }
                stage('Kick off tool_slt_app') {
                    when {
                        expression {
                            def result = currentBuild.currentResult
                            return result == 'SUCCESS' || result == 'UNSTABLE'
                        }
                    }
                    steps {
                        script {
                            echo "Triggering job for branch ${env.BRANCH_NAME}"
                            BRANCH_TO_TAG = env.BRANCH_NAME.replace('/', '%2F')
                            build job: "tool_slt_app/${BRANCH_TO_TAG}", wait: false,
                                parameters: [
                                    string(name: 'tool_slt_build_number', value: String.valueOf(BUILD_NUMBER))
                                ]
                        }
                    }
                }
                stage('Quality Gates') {
                    steps {
                        publishFrontendCoverage()
                        publishCoverage()
                    }
                }
            }
        }
        stage('Publish') {
            when {
                expression {
                    def result = currentBuild.currentResult
                    return result == 'SUCCESS' || result == 'UNSTABLE'
                }
            }
            steps {
                publishToArtifactory()
            }
        }
    }

    post {
        always {
            notifySlackBuildStatus(pingUsers: ("${BRANCH_NAME}" != 'main'), noPingChannel: ("${BRANCH_NAME}" != 'main'))
            cleanWs()
        }
    }
}