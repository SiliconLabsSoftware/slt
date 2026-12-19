#!/usr/bin/env groovy
@Library('studio_pipeline_shared')_ // '_' must be here unless we're importing!
import com.silabs.BaseCbsPipeline

//Update this to update the Simplicity Installer version
PRODUCT_VERSION = "1.4.0-${BUILD_NUMBER}"

// Machine Label Constants
LINUX_LABEL = 'linux64'
WINDOWS_LABEL = 'win64-onprem'
MAC_LABEL = 'm1-macosx-sonoma'
SUPPORTED_MACHINES = [ LINUX_LABEL, WINDOWS_LABEL, MAC_LABEL ]
BUILD_VERSION = "${BUILD_NUMBER}.0.0-${BRANCH_NAME}".replace('/', '-')

LINUX_NVM_DIR = '/opt/jenkins/nvm-0.39.7'

// Build Constants
// TODO: Correct these paths
UNIT_TEST_PATH = 'test-report.json'
UNIT_TEST_LOG_WIN = 'test-report-win.json'
UNIT_TEST_LOG_LINUX = 'test-report-linux.json'
UNIT_TEST_LOG_MAC = 'test-report-mac.json'
COVERAGE_FILE = 'coverage.txt'
COVERAGE_CLASSES_PATH = 'classes'
SONAR_JAR = 'sonar-scanner-cli-4.7.0.2747.jar'
ARTIFACTORY_URL = 'https://artifactory-local.silabs.net/artifactory'

winSecrets = [[path: 'teams/studio/certs/keylockerServiceUser', engineVersion: 2,
            secretValues: [[envVar: 'KEYPAIR_ALIAS', vaultKey: 'keypairAlias'], [envVar: 'SM_API_KEY', vaultKey: 'apiToken'], [envVar: 'THUMB_PRINT', vaultKey: 'certificateThumbprint'], [envVar: 'SM_CLIENT_CERT_PASSWORD', vaultKey: 'clientAuthCertPassword'], [envVar: 'AUTH_CERT', vaultKey: 'clientAuthCert']]]]
// making sure not to match the envar names with electron-builder expected (eg. __) env names so it bypasses our notarize script
appleSecrets = [[path: 'teams/studio/app/Mac', engineVersion: 2,
            secretValues: [[envVar: 'APPLE_API_ISSUER_ID', vaultKey: 'Apple_API_Issuer_ID'], [envVar: 'APPLE_API_KEY__ID', vaultKey: 'APPLE_API_KEY_ID'], [envVar: 'APPLE_API_KEY_CONTENT', vaultKey: 'APPLE_API_KEY']]]]

BASE_ARTIFACTORY_UPLOAD_URL = 'studio-generic-development/slt-app/'

// PR Variables
UPSTREAM_REPO_PROJECT = 'SiliconLabsSoftware'
REPO_PROJECT = env.CHANGE_FORK ?: 'SiliconLabsSoftware'

// Runtime Setup property - path:name
BUILD_FOLDERS = [:]
TEST_FOLDERS = [:]
FILES_TO_PUBLISH = []

/* Any commands that should be run first */
def runInitCmds() {
    sh 'hostname'
    echo "${agentLabel()}"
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

def cloneShallowBuildRepos() {
    runInitCmds()
    def buildBranch = env.CHANGE_BRANCH ?: env.BRANCH_NAME
    def remoteUrl = "https://github.com/${REPO_PROJECT}/slt.git"
    def branchSpec = "*/${buildBranch}"
    def extensions = [[$class: 'ScmName', name: 'slt'], [$class: 'CleanCheckout']]
    def remoteConfig = [credentialsId: 'github-app', url: remoteUrl]
    // Fetch PR source and target together while github-app credentials are active.
    if (env.CHANGE_ID?.trim()) {
        remoteUrl = "https://github.com/${UPSTREAM_REPO_PROJECT}/slt.git"
        branchSpec = "*/PR-${env.CHANGE_ID}"
        remoteConfig = [credentialsId: 'github-app',
                        url: remoteUrl,
                        refspec: pullRequestRefspec()]
        extensions << [$class: 'CloneOption', noTags: true, honorRefspec: true]
    }
    // Make sure we have the new branch checked out
    dir('gh_slt') {
        echo "Clone 'slt' into 'gh_slt' from '${remoteUrl}' with branch '${branchSpec}'"
        checkout poll: false,
                 scm: [$class: 'GitSCM',
                 branches:  [[name: branchSpec]],
                 browser: [$class: 'GithubWeb', repoUrl: "https://github.com/${REPO_PROJECT}/slt"],
                 extensions: extensions,
                 userRemoteConfigs: [remoteConfig]]
        // Clean it
        sh '''  git clean -dxff
                git reset --hard -q'''
        verifyPullRequestTargetRef()
    }
}

def uploadUrl() {
    return "${BASE_ARTIFACTORY_UPLOAD_URL}${BRANCH_NAME}/${BUILD_NUMBER}"
}

def publishArtifacts(path) {
    // For some reason, our mac nodes don't have JF installed so install it now
    def jfCmd = 'jf'
    if (isMacNode()) {
        sh("""
        curl -k -s ${ARTIFACTORY_URL}/tcmgr-generic-production/jf-cli/2.34.1/macos/jf -o jf
        chmod 777 jf
        """)
        jfCmd = './jf'
    }

    // Upload to artifactory
    def baseUploadUrl = "${uploadUrl()}/tmp"

    // Find the files to upload
    def artifactFiles = findFiles(glob: path)
    artifactFiles.each { artifact ->
        def artifactPath = "${artifact}".replace('\\', '/')
        def uploadUrl = "${baseUploadUrl}/${artifact.name}"
        println "publishToArtifactory publishing: ${artifactPath} to ${uploadUrl}"
        def uploadCmds = "'${artifactPath}' --url '${ARTIFACTORY_URL}' '${uploadUrl}'"
        withCredentials([usernamePassword(credentialsId: 'buildsls_password', passwordVariable: 'SL_PASSWORD', usernameVariable: 'SL_USERNAME')]) {
            sh("${jfCmd} rt upload --build-number=${BUILD_NUMBER} --build-name=${BRANCH_NAME} --user ${SL_USERNAME} --password $SL_PASSWORD ${uploadCmds} --target-props \"name='${artifactPath}'\"")
        }
    }

    // Archive the artifacts - this is slow so do it last
    archiveArtifacts artifacts: path, fingerprint: true, allowEmptyArchive: false
}

def finalizeArtifacts() {
    def finalUploadUrl = "${uploadUrl()}"
    def existingUrl = "${finalUploadUrl}/tmp"
    println "Finalizing Artifacts: ${finalUploadUrl} to ${existingUrl}"
    def moveCmd = "'${existingUrl}/' '${finalUploadUrl}/' --flat"
    withCredentials([usernamePassword(credentialsId: 'buildsls_password', passwordVariable: 'SL_PASSWORD', usernameVariable: 'SL_USERNAME')]) {
        sh("jf rt move --user ${SL_USERNAME} --password $SL_PASSWORD --url '${ARTIFACTORY_URL}' ${moveCmd}")
    }
}

def getArtifactSelector() {
    if (params.tool_slt_build_number != null) {
        return specific(params.tool_slt_build_number)
    }
    return lastSuccessful()
}

def runBuildFlowLinux() {
    stage('Clone Repos') {
        try {
            cloneShallowBuildRepos()
        } catch(Exception e) {
            echo "Failed to clone 'gh_slt slt': ${e.message}"
            cloneShallowBuildRepos()
        }

    }
    stage('Copy Artifacts') {
        copyArtifacts filter: "${LINUX_LABEL}/slt_a*", fingerprintArtifacts: true, projectName: "tool_slt/${BRANCH_TO_TAG}", selector: getArtifactSelector()
        sh '''#!/bin/bash
            mv ${LINUX_LABEL}/slt_amd64 gh_slt/projects/slt_app/slt_amd64
            mv ${LINUX_LABEL}/slt_arm64 gh_slt/projects/slt_app/slt_arm64
        '''
    }
    stage('Build Application') {
        dir('gh_slt/projects/slt_app') {
          withEnv(envVars.setEnv() + ["NVM_DIR=${LINUX_NVM_DIR}"]) {
            sh '''#!/bin/bash
                . $NVM_DIR/nvm.sh
                nvm --verison
                nvm install 22.12.0
                nvm use 22.12.0
                node --version
                npm version ${PRODUCT_VERSION}
                npm ci
                mv slt_amd64 slt
                npm run dist -- --linux --x64
                mv slt slt_amd64
                mv slt_arm64 slt
                npm run dist -- --linux --arm64
            '''
          }
        }
    }
    stage('Publish') {
        dir('gh_slt/projects') {
            publishArtifacts('slt_app/dist/*.AppImage')
            publishArtifacts('slt_app/dist/*.deb')
            publishArtifacts('slt_app/dist/*.zip')
            // Keep these explicit since the names must be the same as the old ones!
            publishArtifacts('slt_app/dist/latest-linux.yml')
            publishArtifacts('slt_app/dist/latest-linux-arm64.yml')
        }
    }
}

def runBuildFlowWindows() {
    stage('Clone Repos') {
        try {
            cloneShallowBuildRepos()
        } catch(Exception e) {
            echo "Failed to clone 'gh_slt slt': ${e.message}"
            cloneShallowBuildRepos()
        }
    }
    stage('Copy Artifacts') {
        copyArtifacts filter: "${WINDOWS_LABEL}/slt.exe", fingerprintArtifacts: true, projectName: "tool_slt/${BRANCH_TO_TAG}", selector: getArtifactSelector()
        sh """
            mv ${WINDOWS_LABEL}/slt.exe gh_slt/projects/slt_app/slt.exe
        """
    }
    stage('Build Application') {
        withVault([vaultSecrets: winSecrets]) {
            sh '''
                if [[ $BRANCH_NAME == production* ]]
                then
                rm cert.p12.encd || true
                rm Certificate_pkcs12.p12 || true
                echo "${AUTH_CERT}" >> cert.p12.encd
                fi
            '''
            bat '''
                IF "%BRANCH_NAME:~0,10%"=="production" (
                    set REQUIRE_SIGN_WINDOWS=true
                    set SIGNTOOL_EXE=C:\\Jenkins\\win_sdk_10\\bin\\10.0.22621.0\\x64\\signtool.exe
                    set SMCTL_TOOL_WIN=C:\\Program Files\\DigiCert\\DigiCert Keylocker Tools\\smctl.exe
                    certutil -decode cert.p12.encd Certificate_pkcs12.p12
                    set SM_CLIENT_CERT_FILE=%cd%\\Certificate_pkcs12.p12
                    set SM_HOST=https://clientauth.one.digicert.com
                ) ELSE (
                    set REQUIRE_SIGN_WINDOWS=false
                )

                IF "%REQUIRE_SIGN_WINDOWS%"=="true" (
                    IF NOT EXIST "%SIGNTOOL_EXE%" (
                        echo Signtool does not exist!
                        exit 1
                    )

                    IF NOT EXIST "%SMCTL_TOOL_WIN%" (
                        echo DigiCert Keylocker Tools does not exist!
                        exit 1
                    )

                    "%SMCTL_TOOL_WIN%" windows certsync --keypair-alias=\"%KEYPAIR_ALIAS%\"

                    set SIGN_CMD=%SIGNTOOL_EXE% sign /debug /v /sha1 %THUMB_PRINT% /tr http://timestamp.digicert.com /td sha256 /fd sha256
                ) ELSE (
                    echo Skipping signing Windows Installer
                )

                cd gh_slt/projects/slt_app
                set PATH=C:\\Jenkins\\nvm_symlink;%PATH%
                set NODE_HOME=
                nvm install 22.12.0
                nvm use 22.12.0 x64
                node --version
                call npm version %PRODUCT_VERSION%

                for /f "delims=" %%A in ('node -p "require('./package.json').version"') do (
                    set "APP_VERSION=%%A"
                )
                echo Simplicity Installer App Version: %APP_VERSION%

                call npm ci
                call npm run dist -- --win --x64

                IF "%REQUIRE_SIGN_WINDOWS%"=="true" (
                    echo verify signature
                    "%SIGNTOOL_EXE%" verify /v /all /pa /tw "dist\\SimplicityInstaller-Setup-%APP_VERSION%.exe"
                )
            '''
        }
    }
    stage('Publish') {
        dir('gh_slt/projects') {
            publishArtifacts('slt_app/dist/*.exe')
            publishArtifacts('slt_app/dist/*.blockmap')
            // Keep these explicit since the names must be the same as the old ones!
            publishArtifacts('slt_app/dist/latest.yml')
        }
    }
}

def runBuildFlowMac() {
    stage('Clone Repos') {
        try {
            cloneShallowBuildRepos()
        } catch(Exception e) {
            echo "Failed to clone 'gh_slt slt': ${e.message}"
            cloneShallowBuildRepos()
        }
    }
    stage('Copy Artifacts') {
        copyArtifacts filter: "${MAC_LABEL}/slt_a*", fingerprintArtifacts: true, projectName: "tool_slt/${BRANCH_TO_TAG}", selector: getArtifactSelector()
        sh """#!/bin/bash
            mv ${MAC_LABEL}/slt_amd64 gh_slt/projects/slt_app/slt_amd64
            mv ${MAC_LABEL}/slt_arm64 gh_slt/projects/slt_app/slt_arm64
        """
    }
    stage('Build Application') {
        withVault([vaultSecrets: appleSecrets]) {
            sh '''#!/bin/bash
                set -euo pipefail

                if [[ $BRANCH_NAME == production* ]]
                then
                export REQUIRE_NOTARIZE=true
                authFile="$(pwd)/AuthKey_${APPLE_API_KEY__ID}.p8"
                trap 'rm -f "$authFile"' EXIT
                umask 077
                printf '%s\n' "$APPLE_API_KEY_CONTENT" > "$authFile"
                export APPLE_API_KEY_FILE="$authFile"
                else
                echo skipping notarization for non production branch
                export REQUIRE_NOTARIZE=false
                fi

                cd gh_slt/projects/slt_app
                source /Users/jenkins/.nvm/nvm.sh
                nvm --version
                nvm install 22.12.0
                nvm use 22.12.0
                node --version
                npm version ${PRODUCT_VERSION}
                npm ci

                mv slt_arm64 slt
                npm run dist -- --mac --arm64
                mv slt slt_arm64
                mv slt_amd64 slt
                npm run dist -- --mac --x64

                echo verify signature arm64
                codesign --verify --deep --strict --verbose=4 "./dist/mac-arm64/SimplicityInstaller.app"
                echo verify signature x64
                codesign --verify --deep --strict --verbose=4 "./dist/mac/SimplicityInstaller.app"

                if [ "$REQUIRE_NOTARIZE" == "true" ]
                then
                    echo verify notarization and staple arm64
                    codesign -vvvv -R="notarized" --check-notarization --deep --strict --verbose=4 "./dist/mac-arm64/SimplicityInstaller.app"
                    xcrun stapler validate "./dist/mac-arm64/SimplicityInstaller.app"
                    echo verify notarization and staple x64
                    codesign -vvvv -R="notarized" --check-notarization --deep --strict --verbose=4 "./dist/mac/SimplicityInstaller.app"
                    xcrun stapler validate "./dist/mac/SimplicityInstaller.app"
                fi
            '''
        }
    }
    stage('Publish') {
        dir('gh_slt/projects') {
            publishArtifacts('slt_app/dist/*.dmg')
            publishArtifacts('slt_app/dist/*.zip')
            publishArtifacts('slt_app/dist/*.blockmap')
            // Keep these explicit since the names must be the same as the old ones!
            publishArtifacts('slt_app/dist/latest-arm64-mac.yml')
            publishArtifacts('slt_app/dist/latest-x64-mac.yml')
        }
    }
}

pipeline {
    agent { label LINUX_LABEL }
    options { skipDefaultCheckout() }
    environment {
        GO_BIN = 'go/bin/'
        SBS = 'studio_build/sbs' // Hack for environmentVariables setup
        BRANCH_TO_TAG = env.BRANCH_NAME.replace('/', '%2F')
    }
    stages {
        stage('Build Simplicity Installer Electron App') {
            parallel {
                stage('Linux') {
                    agent { label LINUX_LABEL }
                    environment {
                        // needed for npm to avoid EACCES: permission denied
                        HOME = "${env.WORKSPACE}"
                        LINUX_LABEL = "${LINUX_LABEL}"
                        BUILD_VERSION = "${BUILD_VERSION}"
                        PRODUCT_VERSION = "${PRODUCT_VERSION}"
                    }
                    options { skipDefaultCheckout() }
                    steps {
                        script {
                            runBuildFlowLinux()
                        }
                    }
                    post {
                        always {
                            cleanWs(cleanWhenNotBuilt: true,
                            deleteDirs: true,
                            disableDeferredWipeout: true,
                            notFailBuild: true)
                        }
                    }
                }
                stage('Windows') {
                    agent { label WINDOWS_LABEL }
                    environment {
                        WINDOWS_LABEL = "${WINDOWS_LABEL}"
                        // needed for npm to avoid EACCES: permission denied
                        HOME = "${env.WORKSPACE}"
                        BUILD_VERSION = "${BUILD_VERSION}"
                        PRODUCT_VERSION = "${PRODUCT_VERSION}"
                    }
                    options { skipDefaultCheckout() }
                    steps {
                        script {
                            runBuildFlowWindows()
                        }
                    }
                    post {
                        always {
                            cleanWs(cleanWhenNotBuilt: true,
                            deleteDirs: true,
                            disableDeferredWipeout: true,
                            notFailBuild: true)
                        }
                    }
                }
                stage('MacOSX') {
                    // all mac nodes can now sign and notarize
                    agent { label MAC_LABEL }
                    environment {
                        // needed for npm to avoid EACCES: permission denied
                        HOME = "${env.WORKSPACE}"
                        MAC_LABEL = "${MAC_LABEL}"
                        BUILD_VERSION = "${BUILD_VERSION}"
                        BRANCH_NAME = "${BRANCH_NAME}"
                        PRODUCT_VERSION = "${PRODUCT_VERSION}"
                    }
                    options { skipDefaultCheckout() }
                    steps {
                        script {
                            runBuildFlowMac()
                        }
                    }
                    post {
                        always {
                            cleanWs(cleanWhenNotBuilt: true,
                            deleteDirs: true,
                            disableDeferredWipeout: true,
                            notFailBuild: true)
                        }
                    }
                }
            }
        }
        stage('Move Artifacts to Final Location') {
            steps {
                finalizeArtifacts()
            }
        }
    }
    post {
        always {
            notifySlackBuildStatus(pingUsers: ("${BRANCH_NAME}" != 'main'), noPingChannel: ("${BRANCH_NAME}" != 'main'))
        }
    }
}