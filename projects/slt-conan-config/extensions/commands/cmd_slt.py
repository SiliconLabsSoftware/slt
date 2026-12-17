import json
import os
import sys
import fnmatch
from collections import OrderedDict
from multiprocessing.pool import ThreadPool
from pathlib import Path
from typing import List
from conan.api.model import ListPattern

from conan.api.conan_api import ConanAPI
from conan.api.output import cli_out_write, Color

from conan.cli.command import conan_command, conan_subcommand
from conan.internal.util.files import load
from conan.api.model import PackagesList
from conan.cli.command import conan_command, conan_subcommand, OnceArgument
from conan.cli.args import common_graph_args, validate_common_graph_args
from conan.cli.printers.graph import print_graph_packages, print_graph_basic

#
# Much of this file derives from the conan install command here:
# https://github.com/conan-io/conan/blob/develop2/conan/cli/commands/install.py#L59
#

try:
  from conans.client.graph.install_graph import InstallGraph
except ImportError:
  # from conan 2.17.0, conans.client has been refactored into conan.internal.graph
  # https://github.com/conan-io/conan/commit/fc326dfe1fd264c6879c25e87e1f53db3b9a94d3
  from conan.internal.graph.install_graph import InstallGraph

try:
  from conans.errors import ConanException
except ImportError:
  # From conan version 2.9.0, conans is changed to conan
  # https://github.com/conan-io/conan/pull/17126
  from conan.errors import ConanException


def _serial_pretty_printer(data, indent=""):
    for k, v in data.items():
        if isinstance(v, dict):
            cli_out_write(f"{indent}{k}:")
            _serial_pretty_printer(v, indent=indent+"  ")
        else:
            cli_out_write(f"{indent}{k}: {v}")


def output_text(packages):
  for ref, data in packages.items():
    cli_out_write(ref)
    _serial_pretty_printer(data, indent="  ")


def output_json(packages):
  data = json.dumps(packages, indent=4)
  cli_out_write(data)

# ================== SLT ==================

@conan_command(group="Custom commands")
def slt(conan_api: ConanAPI, parser, *args):
   """
   SLT Commands
   """

# ================== SLT DEPENDENCIES ==================

@conan_subcommand(formatters={"text": output_text, "json": output_json})
def slt_dependencies(conan_api: ConanAPI, parser, subparser, *args):
  """
  SLT dependency list
  """
  common_graph_args(subparser)
  subparser.add_argument("--check-updates", default=False, action="store_true",
                      help="Check if there are recipe updates")
  subparser.add_argument("--filter", action="append",
                      help="Show only the specified fields")
  subparser.add_argument("--package-filter", action="append",
                      help='Print information only for packages that match the patterns')
  subparser.add_argument("-d", "--deployer", action="append",
                      help='Deploy using the provided deployer to the output folder')
  subparser.add_argument("-df", "--deployer-folder",
                      help="Deployer output folder, base build folder by default if not set")
  subparser.add_argument("--build-require", action='store_true', default=False,
                      help='Whether the provided reference is a build-require')
  subparser.add_argument("--output-folder", default="",
                      help='Where to output any generated *.slconf file.')
  args = parser.parse_args(*args)

  # parameter validation
  validate_common_graph_args(args)
  if args.format in ("html", "dot") and args.filter:
      raise ConanException(f"Formatted output '{args.format}' cannot filter fields")

  cwd = os.getcwd()
  path = conan_api.local.get_conanfile_path(args.path, cwd, py=None) if args.path else None
  source_folder = os.path.dirname(path) if args.path else cwd

  # Basic collaborators, remotes, lockfile, profiles
  remotes = conan_api.remotes.list(args.remote) if not args.no_remote else []
  overrides = eval(args.lockfile_overrides) if args.lockfile_overrides else None
  lockfile = conan_api.lockfile.get_lockfile(lockfile=args.lockfile,
                                             conanfile_path=path,
                                             cwd=cwd,
                                             partial=args.lockfile_partial,
                                             overrides=overrides)
  profile_host, profile_build = conan_api.profiles.get_profiles_from_args(args)

  if path:
    deps_graph = conan_api.graph.load_graph_consumer(path, args.name, args.version,
                                                     args.user, args.channel,
                                                     profile_host, profile_build, lockfile,
                                                     remotes, args.update,
                                                     check_updates=args.check_updates,
                                                     is_build_require=args.build_require)
  else:
    deps_graph = conan_api.graph.load_graph_requires(args.requires, args.tool_requires,
                                                     profile_host, profile_build, lockfile,
                                                     remotes, args.update,
                                                     check_updates=args.check_updates)
  print_graph_basic(deps_graph)
  deps_graph.report_graph_error()
  if not deps_graph.error:
    conan_api.graph.analyze_binaries(deps_graph, args.build, remotes=remotes, update=args.update,
                                     lockfile=lockfile)
    print_graph_packages(deps_graph)

    install_graph = InstallGraph(deps_graph)
    install_graph.raise_errors()
    install_order = install_graph.install_order()

    packages = {}

    has_all_packages_local = True
    for level in install_order:
      for install_reference in level:
        for package in install_reference.packages.values():
          for n in package.nodes:
            package_data = {}
            package_data["name"] = n.name
            package_data["version"] = str(n.ref.version)
            package_data["user"] = n.ref.user
            package_data["channel"] = n.ref.channel
            package_data["recipe_revision"] = n.ref.revision
            package_data["package_id"] = n.package_id
            package_data["package_revision"] = n.prev
            
            try:
              # use try-catch in case pkg conan recipe does not have default_options
              # when packageType is list, use first value. otherwise, use value as-is or empty string
              pkgTypeValue = n.conanfile.default_options.get("packageType")
              package_data["package_type"] = pkgTypeValue[0] if isinstance(pkgTypeValue, list) and pkgTypeValue else (pkgTypeValue or "")
            except:
              package_data["package_type"] = ""
              try:
                # set using values from configure()
                if hasattr(n.conanfile, "configure"):
                  opts = n.conanfile.configure()
                  pkgTypeValue = opts.get("packageType")
                  package_data["package_type"] = pkgTypeValue[0] if isinstance(pkgTypeValue, list) and pkgTypeValue else (pkgTypeValue or "")
              except:
                pass
            
            # The remote only has data if it's not local
            package_data["remote_name"] = str(n.binary_remote.name if n.binary_remote else None)
            package_data["remote_url"] = str(n.binary_remote.url if n.binary_remote else None)
            package_data["binary_status"] = str(n.binary)
            is_editable_pkg = False
            try: 
              is_editable_pkg = str(n.recipe).lower().startswith("editable") or str(n.binary).lower().startswith("editable")
            except ConanException:
              pass
            
            # We need to go to the cache to get the package folder because n.package_folder is None
            try:
              
              if is_editable_pkg:
                editable_pkg_path = ""
                try:
                  # use with conan 2.35.0
                  editable_pkg_path = n.conanfile.recipe_folder
                  if isinstance(editable_pkg_path, str) and editable_pkg_path:
                    package_data["package_folder"] = editable_pkg_path
                except ConanException:
                  # use with conan 2.21.0
                  editable_pkg_path = conan_api.local.editable_packages.get_path(n.ref)
                  if isinstance(editable_pkg_path, str) and editable_pkg_path:
                    # get parent path to exclude filename 'conanfile.py'
                    package_data["package_folder"] = str(Path(editable_pkg_path).parent)
                      
              else:
                # The cache API throws an exception if the package is not local but we can't guarantee
                # that the remote and binary status content are exactly what we expect.
                package_data["package_folder"] = str(conan_api.cache.package_path(n.pref))
            except ConanException:
              package_data["package_folder"] = None
            package_data["installed"] = bool(package_data["package_folder"])

            conanfile = n.conanfile
            if hasattr(conanfile, "slt_requirements"):
              package_data["slt_requirements"] = conanfile.slt_requirements()
                        
            if hasattr(conanfile, "python_requires"):
              refs = {}
              for name, pyreq in conanfile.python_requires.items():
                refPath = ""
                if pyreq.path:
                  refPath = pyreq.path
                  
                if pyreq.ref:
                  if pyreq.ref.repr_notime():
                    refs[str(pyreq.ref.repr_notime())] = refPath
                  elif pyreq.ref.revision:
                    refs[str(ref) + "#" + str(ref.revision)] = refPath
              if refs:
                package_data["python_requires"] = ";".join(f"{ref}|{path}" for ref, path in refs.items())
            
            # Generate the package info and then we can grab the build info at the end
            has_all_packages_local = has_all_packages_local and package_data["package_folder"]

            packages[n.pref.repr_notime()] = package_data

    # Everything is local so the install will be a no-op but will get us the SLConf file
    if has_all_packages_local and args.output_folder:
      # Installation of binaries and consumer generators
      try:
        # In 2.21 conan that we use this will throw an exception. Later versions will return it if requested
        conan_api.install.install_binaries(deps_graph=deps_graph, remotes=remotes)
        conan_api.install.install_consumer(deps_graph, ["SLConf"], source_folder, args.output_folder,
                                           deploy=getattr(args, "deployer", None),
                                           deploy_package=getattr(args, "deployer_package", None),
                                           deploy_folder=getattr(args, "deployer_folder", None),
                                           envs_generation=getattr(args, "envs_generation", None))
      except ConanException as e:
        pass

    cli_out_write("--------")

    return packages

# ================== SLT INSTALLED PKGS PATHS ==================

@conan_subcommand()
def slt_installedpkgspaths(conan_api: ConanAPI, parser, subparser, *args):
    """
    Purpose: get package IDs and conan cache path for all installed packages
    
    Return: delimiter '--------' followed by JSON object that contains dictionary, 
    where keys are package IDs (i.e. name/version@user/channel#<recipe_rev>) and 
    values are paths to packages in conan cache.
    
    Output Example:
    --------
    {
      "gcc-arm-none-eabi/14.2.rel1@silabs#7a5e7220af325e610937338dde99651b": "{CONAN_HOME}\\p\\gcc-a999d2e027337f\\p",
      "matter_extension/2.8.0@silabs#94f1d59346c1f1819ceb6bff96ef7418": "{CONAN_HOME}\\p\\mattecce5da49b7e37\\p"
    }
    """
    # currently takes no args
    parser.parse_args(*args)

    # Get all installed packages. Note: list query gets all package data
    package_list = conan_api.list.select(ListPattern("*/*#*:*#*", rrev="*", package_id=None, prev=None))
    
    # For each installed package, get its conan cache path
    result = {}
    for recipe_ref, packages in package_list.items():
        for pref in packages:
            key = f"{recipe_ref.repr_notime()}"
            result[key] = conan_api.cache.package_path(pref)

    # Delimiter indicating start of output
    cli_out_write("--------")
    
    # Print out dict as JSON string
    output_json(result)
    
    return result

# ================== SLT Download Packages ==================

def _load_package_list(file):
    """Load the flat JSON array of Conan references to resolve and download.

    Each entry is searched for independently against every configured
    remote; the file no longer groups packages by remote (see
    _resolve_package).
    """
    try:
        content = json.loads(load(file))
    except Exception as e:
        raise ConanException(f"Invalid file for package download: {file}\n{e}")
    if not isinstance(content, list):
        raise ConanException(
            f"Invalid file for package download: {file}\nExpected a JSON array of package references")
    return content

def _metadata_prefix(pattern: str) -> str:
    """Concrete directory prefix of a metadata glob, before the first wildcard segment."""
    parts = []
    for part in pattern.split("/"):
        if "*" in part:
            break
        if part:
            parts.append(part)
    return os.path.join(*parts) if parts else ""

def _metadata_prefixes_cached(cache_path: str, patterns: List[str]) -> bool:
    return all(
        os.path.exists(os.path.join(cache_path, _metadata_prefix(pattern)))
        for pattern in patterns
    )

@conan_subcommand()
def slt_download_metadata(conan_api: ConanAPI, parser, subparser, *args):
    """
    Purpose: download packages from remote to local cache

    Args:
        -m, --metadata-path: Download the metadata matching the pattern, even if the package is already in the cache and not downloaded
        --package-file: Path to a JSON file containing a flat list of packages to download
        --check-updates: Search every remote for the highest package version instead of stopping at the first remote with a match
        -f, --force: Forcefully download the metadata even if it already exists
        --threads: Number of threads to use for the download

    Package File Format:
    [
      "package_name/package_version@user/channel",
      "package_name/package_version@user/channel#<recipe_rev>", # optional
      "package_name/[>=1.0 <2.0]", # version ranges are supported, same as `conan list`
      ...
    ]

    Each entry is resolved independently against every configured remote (the
    file no longer groups entries by remote - the resolver searches them
    all). By default, resolution stops at the first remote with any match
    and keeps that remote's highest matching version. With --check-updates,
    every remote is searched and the highest version found anywhere wins;
    ties keep whichever remote was found first.

    Return: delimiter '--------' followed by JSON object that contains a dictionary,
    where keys are resolved recipe references (i.e. name/version@user/channel#<recipe_rev>)
    and values are paths to the recipe metadata folder in the conan cache.
    Packages that could not be found on any remote are keyed by the string from the
    package file with a null value. Packages whose metadata path could not be resolved
    after the download also have a null value.

    Output Example:
    --------
    {
      "gcc-arm-none-eabi/14.2.rel1@silabs#7a5e7220af325e610937338dde99651b": "{CONAN_HOME}\\p\\gcc-a999d2e027337f\\d\\metadata",
      "matter_extension/2.8.0@silabs#94f1d59346c1f1819ceb6bff96ef7418": "{CONAN_HOME}\\p\\mattecce5da49b7e37\\d\\metadata",
      "missing_pkg/1.0.0@silabs": null
    }
    """
    subparser.add_argument("-m", "--metadata-path", action='append', required=True,
                        help='Download the metadata matching the pattern, even if the package is '
                             'already in the cache and not downloaded')
    subparser.add_argument("--package-file", action=OnceArgument, required=True, help="Path to a JSON file containing a flat list of packages to download")
    subparser.add_argument("--check-updates", default=False, action="store_true",
                        help="Search every remote for the highest package version instead of "
                             "stopping at the first remote with a match")
    subparser.add_argument("-f", "--force", action="store_true", help="Forcefully download the metadata even if it already exists")
    subparser.add_argument("--threads", type=int, default=20, help="Number of threads to use for the download")

    args = parser.parse_args(*args)

    remotes = conan_api.remotes.list("*")

    def _highest_recipe_ref(found_packages):
        """The recipe_ref with the greatest version among a list-select result."""
        best = None
        for recipe_ref, _ in found_packages.items():
            if best is None or recipe_ref.version > best.version:
                best = recipe_ref
        return best

    # Run the resolver in parallel so it's _fast_
    def _resolve_package(package):
        """Returns (remote_to_download_from, found_packages, recipe_refs, requested_package).

        Without --check-updates, the search stops at the first remote with any match and
        keeps only that remote's highest matching version. With --check-updates, every
        remote is searched and the highest version found anywhere wins; ties keep
        whichever remote was found first.

        remote_to_download_from is None when nothing needs downloading (either the package
        was not found on any remote, or its metadata is already fully cached).
        """
        ref_pattern = ListPattern(package, package_id="*", only_recipe=True)

        winning_remote = None
        winning_ref = None
        for r in remotes:
          try:
            candidate_packages = conan_api.list.select(ref_pattern, None, r)
          except ConanException:
            continue
          if not candidate_packages:
            continue

          candidate_ref = _highest_recipe_ref(candidate_packages)
          if candidate_ref is None:
            continue

          if winning_ref is None or candidate_ref.version > winning_ref.version:
            winning_remote, winning_ref = r, candidate_ref
            if not args.check_updates:
              break

        # Nothing was found on any remote
        if winning_ref is None:
            return None, None, [], package

        found_packages = PackagesList()
        found_packages.add_ref(winning_ref)
        recipe_refs = [winning_ref]
        remote = winning_remote

        # Run the download if we are forcing
        if args.force:
            return remote, found_packages, recipe_refs, package

        # Skip the download only when the metadata is already present for the
        # resolved recipe.
        try:
            cache_path = conan_api.cache.recipe_metadata_path(winning_ref)
        except ConanException:
            # Not in the cache yet, so it must be downloaded
            return remote, found_packages, recipe_refs, package

        if _metadata_prefixes_cached(cache_path, args.metadata_path):
            return None, found_packages, recipe_refs, package
        return remote, found_packages, recipe_refs, package

    packages = _load_package_list(args.package_file)
    # Load the database cache file in a single thread since conan treats the cache file
    # as a source of truth and cannot handle creating it from multiple threads.
    if len(packages) > 0:
      _resolve_package(packages[0])

    thread_pool = ThreadPool(args.threads)
    cli_out_write(f"Resolving packages with {args.threads} parallel threads")
    resolved_packages = thread_pool.map(_resolve_package, packages)
    thread_pool.close()
    thread_pool.join()

    multi_package_list = {}
    for remote, found_packages, _, _ in resolved_packages:
        if remote:
            multi_package_list.setdefault(remote.name, [remote, PackagesList()])[1].merge(found_packages)

    if multi_package_list:
        for _, (remote, package_list) in multi_package_list.items():
            print (f"Downloading {package_list} packages from {remote.name} with {args.metadata_path} metadata paths")
            conan_api.download.download_full(package_list, remote, args.metadata_path)
    else:
        cli_out_write("No packages were downloaded because the package list is empty.")

    # Build the map of resolved recipe reference -> metadata cache path. This is done after
    # the download so that newly downloaded packages are included as well.
    result = {}
    for _, _, recipe_refs, requested_package in resolved_packages:
        if not recipe_refs:
            result[requested_package] = None
            continue
        for recipe_ref in recipe_refs:
            try:
                result[recipe_ref.repr_notime()] = str(conan_api.cache.recipe_metadata_path(recipe_ref))
            except ConanException:
                result[recipe_ref.repr_notime()] = None

    # Delimiter indicating start of output
    cli_out_write("--------")
    output_json(result)
    return result