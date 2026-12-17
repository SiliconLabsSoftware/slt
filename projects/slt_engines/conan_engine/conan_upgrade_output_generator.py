###############################################################################
# @file
# @brief Capture Conan engine command output for comparison before and after an upgrade.
###############################################################################
# # License
# <b>Copyright 2025 Silicon Laboratories Inc. www.silabs.com</b>
###############################################################################
#
# SPDX-License-Identifier: LicenseRef-MSLA
#
# The licensor of this software is Silicon Laboratories Inc. Your use of this
# software is governed by the terms of the Silicon Labs Master Software License
# Agreement (MSLA) available at
# www.silabs.com/about-us/legal/master-software-license-agreement
# By installing, copying or otherwise using this software, you agree to the
# terms of the MSLA.
#
###############################################################################

import argparse
import sys
import os
import subprocess
import shutil
import re
import io

"""
Usage Example
python3 conan_upgrade_output_generator.py -e C:\path\to\conan_engine\\installation\directory\ -f C:\repos\slt\slt_engines\conan_engine\conan_upgrade_input.properties -o C:\output\direcotry -g  ssh://git@stash.silabs.com/~username/repoName.git

How to use:
  1) run this script to execute conan_engine commands *before* conan upgrade and commit output files to git repo.
  2) manually upgrade conan installation used by conan_engine.
  3) run this script to execute commands *after* conan upgrade and commit files to git repo.
  4) use git to compare cmd output to identify which cmds work the same, have change or are broken

"""


# storage for script arguments
class inputs:
     pass



def list_all_dir_files(root_dir=""):
    """
    List all files within provided directory
    Arguments:
        root_dir (string): root directory to list all files
    Return:
        list of files found
    """
    if root_dir == "":
        return []
    #print(f"~~ START: root_dir: {root_dir}")
    files_found = []
    for baseDir, dirs, files in os.walk(root_dir):
        # skip files in these directories
        if "conan/p/" in baseDir or "conan/download_cache/" in baseDir:
            continue
        #print(f"WALKT: baseDir: {baseDir} / dirs: {dirs} / files: {files}")
        for filename in files:
            files_found.append(os.path.join(baseDir, filename))
    return files_found


def load_engine_cmds(path, separator="=", comment_prefix="#", cmd_var_values=None):
    """
        Read commands from properties file and tokenize each command. Then load 
        in array of arrays as key:value pairs. Note: Order of commands is preserved 
        so that they can be executed in sequential order.
        Arguments: 
            path (string): path to properties file with commands
            separator (string): string with key-value delimiter of commands in properties files
            comment_prefix (string): string used as prefix for lines with comments in properties file
            cmd_var_values (dict): find and replace {VARIABLE_NAME} within cmd with its corresponding value from dict
        Return:
            list of lists: each element is a list, where index-0 is key (e.g. filename.txt) and index-1...n are command args (e.g. [install, --id, matter_extension, --pretty-print])
    """
    #print(f"--- START: load_engine_cmds(path: {path} / sep: {separator}/ comment: {comment_prefix}/ var_vals: {cmd_var_values}) ---")
    if not os.path.exists(path):
        return ValueError("Error: no cmd file provided")
    cmds = []
    try:
        with open(path, 'r') as cmdsFile:
            for line_num, line in enumerate(cmdsFile, 1):
                cleanLine = line.strip()
                if len(cleanLine) > 0 and not cleanLine.startswith(comment_prefix):
                    # split into key-value
                    values_arr = cleanLine.split(separator, maxsplit=1)

                    if len(values_arr) == 2:
                        
                        key = values_arr[0].strip()
                        if key == "CLEAR_INSTALLATION_DIR":
                            clearCmd = ["CLEAR_INSTALLATION_DIR"]
                            cmds.append(clearCmd)
                            continue
                        # tokenize command
                        argsStr = values_arr[1].strip()
                        argsArr = []
                        if len(argsStr) > 0:
                            args = re.split(r"\s+", argsStr)
                            # substitue {VARIABLE_NAME} with real value
                            replace_cmd_vars(args, cmd_var_values)
                        else:
                           print(f"Failed to parse. ArgsStr is empty. Skip line {line_num}. Content: '{line}'")
                           continue
                        # add to array of arrays
                        if len(key) > 0 and len(args) > 0:
                            argsArr.append(key)
                            argsArr.extend(args)
                            cmds.append(argsArr)
                        else:
                           print(f"Failed to parse. Key or Args is empty. Skip line {line_num}. Content: '{line}'")
                           continue
                    else:
                        print(f"Skip line {line_num} due to invalid format: '{line}'")
    except FileNotFoundError:
        print(f"Error: '{path}' not found")
    except Exception as e:
        print(f"Unexpected error: '{e}'")
    return cmds

def replace_cmd_vars(args=[], cmd_vars_map=None):
    """
    Find and replace {VARIABLE_NAME} within command with real value from dict
    Arguments:
        args (list): list of command arguments, e.g. [filename.txt, install, --id, matter_extension, -g slconf -of {SLCONF_OUTPUT_DIR}] 
        cmd_vars_map (dict): dict where keys is variable name string and value is variable value, e.g. {"{SLCONF_OUTPUT_DIR}":"/path/to/output/dir"}
    Return:
        list with updated cmd values
    """
    #print(f"---START: replace_cmd_vars(args: {args} / vars: {cmd_vars_map})")
    if len(args) == 0 or len(cmd_vars_map) is None:
        return

    for index, value in enumerate(args):
        var_value = cmd_vars_map.get(value, "")
        if len(var_value) > 0:
            args[index] = var_value
            #print(f"--- REPLACE: {value} > {var_value}")

def delete_dir_contents(dir_path=""):
    """
    Delete directory and its contents. Use OS native cmds to delete files.
    Note: for some reason, using shutil.rmtree(path) on WinOs causes disk 
    space to not be reclaimed by OS, causing disk space to shrink. hence, 
    reason for using native OS cmds 
    Arguments:
        dir_path (string): path to directory to delete
    
    """
    #print(f"~~~ START: delete_dir_contents('{dir_path}') ")
    if os.path.exists(dir_path):
        # Use native OS commands to delete dir files.
        # Do not use shutil.rmtree(path) since disk space
        # for deleted files is not reclaimed by OS
        cmdTokens = []
        useAsShell = False
        if sys.platform == 'win32':
            cmdTokens.append("cmd.exe")
            cmdTokens.append("/c")
            cmdTokens.append(f"rmdir /s /q {dir_path}")
            useAsShell=True
        else:
            # cmds for MacOS/Linux
            cmdTokens.append("rm")
            cmdTokens.append("-rf")
            cmdTokens.append(dir_path)
        if len(cmdTokens) > 0:
            try:
                # execute in shell on native OS
                result = subprocess.run(cmdTokens, shell=useAsShell, capture_output=False, text=True, check=True)
                #print("Standard Output:")
                #print(result.stdout)
                #if result.stderr:
                #    print("\nStandard Error:")
                #    print(result.stderr)
                #print(f"\nReturn Code: {result.returncode}")

            except Exception as e:
                print(f"Unexpected error executing command. Cause: {e}")
    else:
        print(f"Skip delete. Directory does not exist: '{dir_path}'");

def execute_engine_cmd(conanEngineExePath=None, cmdTokens=[], outputDirPath="", conan_home_dir_path=""):
    """
    Execute conan_engine command and store output in file within output directory
    Arguments:
        conanEngineExePath (string): path to conan_engine executable
        cmdTokens (string array): index-0 is key (e.g. filename.txt) and index-1...n are command args (e.g. [install, --id, matter_extension, --pretty-print])
        outputDirPath (string): path to output directory to store cmd output files; created if do not exist
        conan_home_dir_path (string): path to override default CONAN_HOME directory
    """
    # verify inputs are set
    if conanEngineExePath is None or conanEngineExePath == "":
        raise ValueError("No path to conan engine executable provided")
    if cmdTokens is None or len(cmdTokens) == 0:
        raise ValueError("No command provided")
    if outputDirPath is None or outputDirPath == "":
        raise ValueError("No path to output directory provided")
    if conan_home_dir_path is None or conan_home_dir_path == "":
        raise ValueError("No path to conan home directory provided")

    outputFilename = ""
    # delete CONAN_HOME directory contents
    if cmdTokens[0] == "CLEAR_INSTALLATION_DIR":
        #print(f"~~~~ COMMAND: {cmdTokens[0]}")
        delete_dir_contents(conan_home_dir_path)
        return {}
    # list CONAN_HOME directory contents to file in output
    elif cmdTokens[1] == "{LIST_CONAN_HOME_DIR_FILES}":
        #print(f"~~~~ COMMAND: {cmdTokens[1]}")
        conan_config_files = list_all_dir_files(conan_home_dir_path)
        output_file = os.path.join(outputDirPath,cmdTokens[0])
        print(f"Write output to '{output_file}'")
        with open(output_file, "w") as f:
            for path in conan_config_files:
                print(f"CONAN HOME DIR CONTENTS: {path}")
                f.write(path + os.linesep)
        return {}
    else:
        # prepare for command execution
        outputFilename = cmdTokens[0]
        if len(cmdTokens) > 1:
            cmdTokens[0] = conanEngineExePath
    
    baseOutputFilename, outputFilenameExt = os.path.splitext(outputFilename)

    # last minue {SLCONF_OUTPUT_DIR} substitution, e.g. conan_eninge.exe install <args> -slconf {SLCONF_OUTPUT_DIR}
    for index, token in enumerate(cmdTokens):
        if token == "{SLCONF_OUTPUT_DIR}":
            slconfDir = os.path.join(outputDirPath, baseOutputFilename)
            try:
                if os.path.exists(slconfDir):
                    delete_dir_contents(slconfDir)
                os.makedirs(slconfDir)
                cmdTokens[index] = slconfDir
                print(f"Set slconfDir > {slconfDir}")
            except Exception as e:
                print(f"Failed to get base output filename: {outputFilename}")

    #print(f"~~~~ COMMAND: {cmdTokens}")
    try:
        # execute cmd. do not use shell for cmd execution
        result = subprocess.run(cmdTokens, capture_output=True, text=True, check=True)
        # collect output in string buffer
        cmdOutputBuffer = io.StringIO()
        cmdOutputBuffer.write("Standard Output:"+os.linesep)
        cmdOutputBuffer.write(result.stdout)
        if result.stderr:
            cmdOutputBuffer.write(os.linesep)
            cmdOutputBuffer.write("Standard Error:"+os.linesep)
            cmdOutputBuffer.write(os.linesep)
        cmdOutputBuffer.write(f"Return Code: {result.returncode}"+os.linesep)
        cmdOutputContent = cmdOutputBuffer.getvalue()

        outputfileBuffer = io.StringIO()
        outputfileBuffer.write(f"========================= {outputFilename} ===========================")
        outputfileBuffer.write(os.linesep)
        outputfileBuffer.write(f"COMMAND: {cmdTokens}")
        outputfileBuffer.write(os.linesep)
        outputfileBuffer.write(os.linesep)
        outputfileBuffer.write(cmdOutputContent)
        outputContent = outputfileBuffer.getvalue()
        
        # write output to cmd filename.txt in output dir
        outputPath = os.path.join(outputDirPath, outputFilename)
        with open(outputPath, 'w') as outfile:
            outfile.write(outputContent)
        # write output to special file with all output from all commands
        allOutputPath = os.path.join(outputDirPath, "alloutput.txt")
        with open(allOutputPath, 'a') as allfile:
            allfile.write(outputContent)
        # write output to stdout
        print(outputContent)
    except subprocess.CalledProcessError as e:
        print(f"Error executing command: {e}")
        print(f"Command: {e.cmd}")
        print(f"Return Code: {e.returncode}")
        print(f"Output: {e.stdout}")
        print(f"Error output: {e.stderr}")
    except FileNotFoundError as fnfe:
        print("Error: execute cmd failed. Reason: {fnfe}")
    except Exception as e:
        print(f"Unexpected error executing command. Cause: {e}")


    return {}



def validate_args(args_map=None):
    """
    Validate script argument values. Throw exception for invalid value for required args. 
    Argument values for paths are verified and created if necessary
    Arguments:
        args_map (struct): struct with argument values
    Exception:
        thrown when argument value is invalid
    """
    #print("--- START: validate_args() ---")
    if args_map is None:
        raise ValueError("Error: no validation because no arg values provided")

    # confirm was have values
    if args_map.engine_dir is None or args_map.engine_dir == "":
        raise ValueError("Error: no conan engine directory path provided")
    if args_map.cmd_file is None or args_map.cmd_file == "":
        raise ValueError("Error: no cmd file provided")
    if args_map.output_dir is None or args_map.output_dir == "":
        raise ValueError("Error: no output directory path provided")


    # verify paths exist. for dir paths, create and set them. report any problems
    # Engine Dir
    if not os.path.exists(args_map.engine_dir):
        raise ValueError("Error: conan engine directory does not exist")
    else:
        print(f"Conan Engine Directory exists: {args_map.engine_dir}")
        conan_engine_exe_path = get_conan_engine_exe_path(args_map.engine_dir)
        #conanEngineExeName = "conan_engine"
        #if sys.platform == 'win32':
        #    conanEngineExeName = conanEngineExeName + ".exe"
        #conanEngineExePath = os.path.join(args_map.engine_dir, conanEngineExeName)
        if not os.path.exists(conan_engine_exe_path):
            raise ValueError("Error: conan engine executable does not exist")
    # Cmd File
    if not os.path.exists(args_map.cmd_file):
        raise ValueError("Error: cmd file does not exist")
    # Output Dir
    if not os.path.exists(args_map.output_dir):
        os.makedirs(args_map.output_dir)
        print(f"Created directory: {args_map.output_dir}")
    else:
        print(f"Directory already exists: {args_map.output_dir}")
    # Conan Home Dir
    if args_map.conan_home_dir is None or args_map.conan_home_dir == "":
        args_map.conan_home_dir = os.path.join(os.path.expanduser("~"), ".silabs", "slt", "installs", "conan")
    if not os.path.exists(args_map.conan_home_dir):
        os.makedirs(args_map.conan_home_dir)
        print(f"Created directory: {args_map.conan_home_dir}")
    else:
        print(f"Directory already exists: {args_map.conan_home_dir}")




def get_conan_engine_exe_path(engine_dir=None):
    """
    Provide path to conan_engine executable based on root direcotry provided
    Arguments:
        engine_dir (string): path to directory containing conan_engine executable
    Return:
        string with path to  conan_engine executable
    """
    if engine_dir is None:
        return ValueError("Conan Engine Dir path is None");

    conanEngineExeName = "conan_engine"
    if sys.platform == 'win32':
        conanEngineExeName = conanEngineExeName + ".exe"

    return os.path.join(engine_dir, conanEngineExeName)

def reset_output_dir(dir_path=""):
    """
    Delete output directory and its contents. Then create empty output directory
    Arguments:
        dir_path (string): path to output directory
    Exception:
        thrown on failure to delete or create output directory
    """
    delete_dir_contents(dir_path)
    try:
        os.makedirs(dir_path, exist_ok=True)
        print(f"Reset directory: {dir_path}")
    except OSError as e:
        print(f"Failed to reset directory: {dir_path}. Reason: {e}")

def clone_git_repo(dir_path="", git_url=""):
    """
    Clone git repo as output directory. This is necessary for storing output 
    files *before* and *after* conan upgrade. git can be used to diff output files
    and indicate changes in output and behavior.
    Arguments:
        dir_path (string): used as current working directory for git repo
        git_url (string): URL to git repo; it must exist already
    Exception:
        thrown on failure to clone git repo
    """
    if len(dir_path) == 0 or len(git_url) == 0:
        print("Skip clone git repo. dir_path or git_url is empty")
        return
    try:
        cmdTokens = ['git', 'clone', git_url, "."]
        result = subprocess.run(cmdTokens, cwd=dir_path, capture_output=False, text=True, check=True)
        # cmdOutputBuffer = io.StringIO()
        # cmdOutputBuffer.write("Standard Output:"+os.linesep)
        # cmdOutputBuffer.write(result.stdout)
        # if result.stderr:
            # cmdOutputBuffer.write(os.linesep)
            # cmdOutputBuffer.write("Standard Error:"+os.linesep)
            # cmdOutputBuffer.write(os.linesep)
        # cmdOutputBuffer.write(f"Return Code: {result.returncode}"+os.linesep)
        # cloneOutput = cmdOutputBuffer.getvalue()
        # print(cloneOutput)
    except Exception as e:
        print(f"Failed to clone git repo. Dir:{dir_path} / Git: {git_url} / Error: {e}")

def main(argv=None):
    """
    main() to parse args and initiate command output generation
    """
    #print("--- START: main() ---")
    conanEngineDir_ArgName = "--conan-engine-dir"
    cmdFile_ArgName = "--cmd-file"
    outputDir_ArgName = "--output-dir"
    conanHomeDir_ArgName = "--conan-home-dir"
    gitUrl_ArgName = "--git-url"
    
    # parser to parse input arguments
    parser = argparse.ArgumentParser(description="Generate output for conan engine commands for conan upgrade", exit_on_error=False)
    parser.add_argument("-e",conanEngineDir_ArgName, dest="engine_dir", help="Path to directory with conan_engine installation. Required.", required=True)
    parser.add_argument("-f",cmdFile_ArgName, dest="cmd_file", help="Path to properties file with conan_engine commands to execute. Required.", required=True)
    parser.add_argument("-o", outputDir_ArgName, dest="output_dir", help="Path to directory to store file with command output. Required.", required=True)
    parser.add_argument("-c", conanHomeDir_ArgName, dest="conan_home_dir", help="Path to conan home directory. Optional. Default: ~/.silabs/slt/installs/conan")
    parser.add_argument("-g", gitUrl_ArgName, dest="git_url", help="URL to git repo to clone into output_dir. Optional")
    try:
        #print("--- START: parser.parse_args() ---")
        parser.parse_args(args=argv, namespace=inputs)
        
        # valid input argument values
        validate_args(inputs)

        # set optional args to empty string when not set
        if inputs.conan_home_dir is None:
            inputs.conan_home_dir = ""
        if inputs.git_url is None:
            inputs.git_url = ""

        # set CONAN_HOME directory
        conan_home_dir = ""
        if len(inputs.conan_home_dir) > 0:
            conan_home_dir = inputs.conan_home_dir
        else:
            conan_home_dir = os.path.join(os.path.expanduser("~"), ".silabs", "slt", "installs", "conan")

        # dict for substituting {VARIABLE_NAME} within cmds
        cmd_var_val_map = {
            "{CONAN_HOME_DIR}":conan_home_dir,
            "{CONAN_CONFIG_SRC}": os.path.join(inputs.engine_dir,"slt-conan-config.zip")
        }
        #print(f"cmd_var_val_map: {cmd_var_val_map}")
        
        # load up cmds from input file
        cmds_map = load_engine_cmds(path=inputs.cmd_file,  cmd_var_values=cmd_var_val_map)
        #print("======== Commands ======")
        #print(cmds_map)

        # reset output directory
        reset_output_dir(inputs.output_dir)
        
        # clone git repo for comparing output files *before* and *after* conan upgrade
        clone_git_repo(inputs.output_dir, inputs.git_url)

        # create path to special file with output from all cmds executed
        allOutputPath = os.path.join(inputs.output_dir, "alloutput.txt")
        if os.path.exists(allOutputPath):
            try:
                os.remove(allOutputPath)
            except Exception as e:
                print(f"Failed to delete '{allOutputPath}'/ Error: {e}")

        # execute each cmd
        for cmdTokens in cmds_map:
            print(f"Execute: {cmdTokens}")
            execute_engine_cmd(get_conan_engine_exe_path(inputs.engine_dir), cmdTokens, inputs.output_dir, conan_home_dir)

    except (argparse.ArgumentError, Exception) as e:

        print(f"Invalid input arg value: {e}")
        parser.print_help()
        #parser.print_usage()



if __name__ == "__main__":
    main(sys.argv[1:])
