###############################################################################
# @file
# @brief Generate SLConf settings from Conan dependencies and toolchain environments.
###############################################################################
# # License
# <b>Copyright 2026 Silicon Laboratories Inc. www.silabs.com</b>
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

from conan import ConanFile
from conan.tools.files import save
from conan.tools.env.virtualbuildenv import VirtualBuildEnv
from conan.tools.env.virtualrunenv import VirtualRunEnv
import platform
from conan.tools.env import Environment

# Map of environment variables to their corresponding toolchain keys in the .slconf file.
# Each entry maps an environment variable name to the toolchain key that will be used
# in the [toolchain] section of the generated .slconf file.
TOOLCHAIN_PACKAGES_ENV_VAR = {"ARM_GCC_DIR": "gcc", "ARM_LLVM_DIR": "llvm", "ARM_IAR_DIR": "iar"}

def strip_path_variables(s: str, sep: str) -> str:
    """
    Strip path variables from a string by removing path separators and dollar signs.

    This method removes path variable markers (like $PATH$) from environment
    variable strings, cleaning up infix, postfix, and prefix occurrences.

    Parameters
    ----------
    s : str
        The input string containing path variables to be stripped.
    sep : str
        The path separator character used in the string.

    Returns
    -------
    str
        The cleaned string with path variable markers removed.

    Examples
    --------
    >>> self._strip_path_variables("$PATH$/usr/bin:$PATH$", ":")
    "/usr/bin"
    >>> self._strip_path_variables("$PATH$", ":")
    ""
    """
    s = s.replace(f"{sep}${sep}", sep)  # infix
    s = s.rstrip(f"{sep}$")  # postfix
    s = s.strip(f"${sep}")  # prefix
    return s


def get_package_name_and_version(path: str, package_path_map: dict[str, tuple[str, str]]) -> str:
    """
    Get package name and version as a comment string for a given path.

    Searches through the package path mapping to find which package contains
    the given path and returns a formatted comment string.

    Parameters
    ----------
    path : str
        The file system path to match against package folders.
    package_path_map : dict
        Mapping of package folders to (name, version, user and channel) tuples.

    Returns
    -------
    str
        A formatted comment string containing package name and version,
        or empty string if no match is found.

    Examples
    --------
    >>> pkg_map = {"/path/to/gcc": ("gcc-toolchain", "11.2.0")}
    >>> self._get_package_name_and_version("/path/to/gcc/bin", pkg_map)
    "  # gcc-toolchain/11.2.0"
    >>> self._get_package_name_and_version("/path/to/llvm/bin/llvm-config", pkg_map)
    ""
    """
    # Returns the package name and version as a comment
    for pkg_folder, (name, version, user, channel) in package_path_map.items():
        if path.startswith(pkg_folder):
            if channel is None:
                channel = "_"
            if user is None:
                user = "_"
            return f"  # {name}/{version}@{user}/{channel}"
    return ""

def convert_to_unc_path(path: str) -> str:
    """
    Convert a Windows path to UNC extended-length format with proper escaping.

    Handles paths that may already have UNC prefixes and ensures proper
    backslash escaping for string literal representation in config files.

    Parameters
    ----------
    path : str
        The file system path to convert.

    Returns
    -------
    str
        The UNC-formatted path with escaped backslashes for string literals.

    Examples
    --------
    >>> convert_to_unc_path("C:\\Program Files\\tool")
    "\\\\\\\\?\\\\C:\\\\Program Files\\\\tool"
    >>> convert_to_unc_path("\\\\?\\C:\\Program Files\\tool")  # Raw UNC
    "\\\\\\\\?\\\\C:\\\\Program Files\\\\tool"
    >>> convert_to_unc_path("\\\\\\\\?\\\\C:\\\\Program Files\\\\tool")  # Already escaped
    "\\\\\\\\?\\\\C:\\\\Program Files\\\\tool"
    """
    # Check if already escaped UNC path (starts with \\\\?\\)
    if path.startswith("\\\\\\\\?\\\\"):
        return path
    
    # Check if raw UNC path (starts with \\?\)
    elif path.startswith("\\\\?\\"):
        return path.replace("\\", "\\\\")
    
    # Regular path, add UNC prefix and escape
    else:
        unc_path = "\\\\?\\" + path
        return unc_path.replace("\\", "\\\\")

class SLConf:
    def __init__(self, conanfile: ConanFile):
        """
        Initialse the SLConf generator.

        Parameters
        ----------
        conanfile : ConanFile
            The Conan recipe instance containing dependency and environment information.
        """
        self._conanfile = conanfile

    def _load_env_variable(self, all_envs: list[Environment], var_name: str) -> list[str]:
        """
        Load and process an environment variable from multiple environment contexts.

        Extracts the specified environment variable from all provided environment
        contexts, strips path variables, and returns a sorted list of unique paths.

        Parameters
        ----------
        all_envs : list
            List of environment objects to search through.
        var_name : str
            The name of the environment variable to extract.

        Returns
        -------
        list of str
            Sorted list of unique paths found in the environment variable
            across all environment contexts.
        """
        all_paths = set()
        
        for env in all_envs:
            pathsep = env._pathsep  # Typically ";" on Windows, ":" on Unix
            # Windows should have the pathsep as ";" but conanfile.py in build_env uses ":" but conanfile.txt uses ";"
            # Given that all of our tools are provided in the BUILD context.
            # We have two options here:
            # 1. Use the pathsep from the env object, and set the "os" setting in the conanfile.py
            # 2. Hack the pathsep object to be ";" on windows, and ":" on Linux and Mac.
            # ref: https://github.com/conan-io/conan/blob/develop2/conan/internal/subsystems.py#L121
            # This has be to be fixed in the option 1, the conanfile.py
            raw_paths = env.get(var_name, default=f"{pathsep}$", variable_reference="$")
            raw_paths = strip_path_variables(raw_paths, pathsep)
            if raw_paths:
                # Split using the correct separator
                paths = raw_paths.split(pathsep)
                # Filter out empty strings if any
                paths = [p for p in paths if p]
                all_paths.update(paths)
        return sorted(all_paths)

    def generate(self):
        """
        Generate the .slconf configuration file from Conan dependencies.

        This method creates a configuration file that contains:
        - Tool paths from dependency packages
        - SLC SDK package paths
        - SLC exporter template paths
        - Toolchain configurations

        The generated file follows the .slconf format with sections for [core],
        [slc], and [toolchain] as needed based on available dependencies.

        # Docs: https://confluence.silabs.com/spaces/UC/pages/496357049/SLT+Interactions+and+Guides
        
        Examples
        --------
        The generated .slconf file will have a format like:
        
        ```
        # Generated by the Conan .slconf exporter. Modifications will be overwritten.
        
        [core]
        tool-path = [
            "/path/to/tool",  # package/version
        ]
        
        [slc]
        sdk-package-path = [
            "/path/to/sdk",  # sdk-package/version
        ]
        
        [toolchain]
        gcc = "/path/to/gcc"  # gcc-package/version
        ```
        """
        # Some tools add to build_env and some to run_env so search both
        build_env = (
            VirtualBuildEnv(self._conanfile)
            .environment()
            .vars(self._conanfile, scope="build")
        )
        run_env = (
            VirtualRunEnv(self._conanfile)
            .environment()
            .vars(self._conanfile, scope="run")
        )
        all_envs = [build_env, run_env]

        # Build a mapping from package_folder to (name, version)
        package_path_map = {}
        for dep in getattr(self._conanfile, "dependencies", {}).values():
            pkg_folder = getattr(dep, "package_folder", None)
            pkg_folder = convert_to_unc_path(pkg_folder) if platform.system() == "Windows" else pkg_folder
            if pkg_folder:
                package_path_map[pkg_folder] = (dep.ref.name, dep.ref.version, dep.ref.user, dep.ref.channel)

        content = []
        content.append(
            "# Generated by the Conan .slconf exporter. Modifications will be overwritten."
        )

        # Collect toolchain paths and entries in a single pass
        toolchain_entries = {}
        toolchain_paths_set = set()
        for env_var, tcKey in TOOLCHAIN_PACKAGES_ENV_VAR.items():
            toolchain_paths = self._load_env_variable(all_envs, env_var)
            for toolchain_path in toolchain_paths:
                toolchain_entries[tcKey] = toolchain_path
                toolchain_paths_set.add(toolchain_path)
        
        # Tools are added to runenv_info/buildenv_info PATH by their package. The dependent must use tool_requires
        # combined with the visible=True trait to make the tool available to its transitive dependents.
        # Filter out toolchain paths to avoid duplication with [toolchain] section.
        tool_paths = self._load_env_variable(all_envs, "PATH")
        # Remove paths that will be in [toolchain] section to avoid duplication
        tool_paths = [path for path in tool_paths if path not in toolchain_paths_set]

        if tool_paths:
            content.append("")
            content.append("[core]")
            content.append("tool-path = [")
            for i, path in enumerate(tool_paths):
                # Convert to UNC path on Windows
                converted_path = convert_to_unc_path(path) if platform.system() == "Windows" else path
                # Find the best matching package_folder
                comment = get_package_name_and_version(converted_path, package_path_map)
                line = f'    "{converted_path}",{comment}'
                content.append(line)
            content.append("]")

        # SLC SDK content is added to runenv_info SLC_SDK_PACKAGE_PATH by its package.
        # SLC Exporter Templates are added to runenv_info SLC_EXPORTER_TEMPLATE_PATH by their package.
        # These variables become available in the buildenv of the top-level sample app.
        sdk_paths = self._load_env_variable(all_envs, "SLC_SDK_PACKAGE_PATH")
        exporter_paths = self._load_env_variable(all_envs, "SLC_EXPORTER_TEMPLATE_PATH")

        if sdk_paths or exporter_paths:
            content.append("")
            content.append("[slc]")

        if sdk_paths:
            content.append("sdk-package-path = [")
            for i, path in enumerate(sdk_paths):
                # Convert to UNC path on Windows
                converted_path = convert_to_unc_path(path) if platform.system() == "Windows" else path
                # Find the best matching package_folder
                comment = get_package_name_and_version(converted_path, package_path_map)
                line = f'    "{converted_path}",{comment}'
                content.append(line)
            content.append("]")

        if exporter_paths:
            content.append("exporter-templates = [")
            for i, path in enumerate(exporter_paths):
                # Convert to UNC path on Windows
                converted_path = convert_to_unc_path(path) if platform.system() == "Windows" else path
                # Find the best matching package_folder
                comment = get_package_name_and_version(converted_path, package_path_map)
                line = f'    "{converted_path}",{comment}'
                content.append(line)
            content.append("]")

        content.append("")

        # Output toolchain entries (collected above)
        if toolchain_entries:
            content.append("[toolchain]")
            for tcKey, toolchain_path in toolchain_entries.items():
                # Convert to UNC path on Windows
                converted_toolchain_path = convert_to_unc_path(toolchain_path) if platform.system() == "Windows" else toolchain_path
                # Find the best matching package_folder
                comment = get_package_name_and_version(
                    converted_toolchain_path, package_path_map
                )
                line = f'{tcKey} = "{converted_toolchain_path}" {comment}'
                content.append(line)
        
        final_content = "\n".join(content)
        save(self._conanfile, "conan.slconf", final_content)
