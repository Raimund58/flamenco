# SPDX-FileCopyrightText: 2026 Blender Authors
# SPDX-License-Identifier: GPL-3.0-or-later

"""BAT v2 support for Flamenco.

NOTE: This module uses late imports to avoid importing BAT v2 until it's really
necessary. Functions should _only_ be called from Blender 5.1+ (Python 3.13+),
as BAT uses language features that were not available in 5.0 (Python 3.11).
"""

from __future__ import annotations

__all__ = (
    "CopyFileFunc",
    "BATPackReporter",
    "BATPackState",
    "BATPackInfo",
    "pack_start",
    "pack_update",
)

import dataclasses
import enum
from pathlib import Path, PurePath
from typing import Any, Callable, Protocol, TypeAlias

# Alias some types from blender_asset_tracer so that we can use type annotations
# without having to import from BATv2.
FileDependencyRepository: TypeAlias = Any
BackgroundRewriter: TypeAlias = Any

# Function that takes arguments (source, destination) and copies a single file.
#
# The destination is always a relative path. It is up to the caller to determine
# what to do with it (prefix it with a local path, send it to the Shaman server
# as-is, etc.).
CopyFileFunc: TypeAlias = Callable[[Path, PurePath], None]


class BATPackReporter(Protocol):
    """The code below calls these functions to let the Flamenco add-on know what BAT is doing.

    TODO: include a way for Flamenco to abort the packing process.
    """

    def on_copy_start(self, src: Path, dest: PurePath) -> None:
        pass

    def on_copy_done(self, src: Path, dest: PurePath) -> None:
        pass

    def on_rewrite_error(
        self, blendfile: Path, path_in_pack: PurePath, errormsg: str
    ) -> None:
        pass

    def on_rewrite_done(self, blendfile: Path, path_in_pack: PurePath) -> None:
        pass

    def on_missing_file(self, blendfile: Path, path_in_pack: PurePath) -> None:
        pass


class BATPackState(enum.Enum):
    STARTING = 1
    REWRITING = 2
    COPYING_FILES = 3
    DONE = 4


@dataclasses.dataclass
class BATPackInfo:
    state: BATPackState
    project_root: Path
    copy_file: CopyFileFunc
    reporter: BATPackReporter

    # BAT dependency info. Contains all the files that need to be copied to the
    # render farm.
    deps_repo: FileDependencyRepository

    # Set of files that need path rewriting before sending to the farm.
    blendfiles_to_rewrite: set[Path]

    rewriter: BackgroundRewriter | None = None


def pack_start(
    project_root: Path,
    copy_file: CopyFileFunc,
    reporter: BATPackReporter,
    *,
    use_relative_only: bool,
) -> BATPackInfo:
    """Investigate what's needed to create a BAT pack."""
    from .submodules import file_usage, path_rewriting

    # Investigate the currently-open blend file, and figure out the dependencies.
    options = file_usage.Options(
        use_relative_only=use_relative_only,
    )
    deps_repo = file_usage.dependencies_of_current_blendfile(project_root, options)

    # Check which files actually need rewriting, and which ones are already cached.
    blendfiles_to_rewrite = path_rewriting.determine_files_to_rewrite(deps_repo)

    return BATPackInfo(
        BATPackState.STARTING,
        project_root,
        copy_file,
        reporter,
        deps_repo,
        blendfiles_to_rewrite,
    )


def pack_update(pack_info: BATPackInfo) -> bool:
    """Perform a step of the packing process.

    Returns whether there are more steps to do (True) or the process is done (False).
    """
    match pack_info.state:
        case BATPackState.STARTING:
            if pack_info.blendfiles_to_rewrite:
                pack_info.state = BATPackState.REWRITING
            else:
                pack_info.state = BATPackState.COPYING_FILES

        case BATPackState.REWRITING:
            if pack_info.rewriter is None:
                # Rewrite step 1: create the rewriter process & queue up files.
                _path_rewriter_create(pack_info)
            elif not pack_info.rewriter.all_rewrites_done:
                # Rewrite step 2: update until done.
                pack_info.rewriter.update()
            else:
                # Rewrite step 3: shutdown and move to next state.
                pack_info.rewriter.shutdown()
                pack_info.state = BATPackState.COPYING_FILES

        case BATPackState.COPYING_FILES:
            if not _copy_next_file(pack_info):
                pack_info.state = BATPackState.DONE

        case BATPackState.DONE:
            return False

    return True


def _path_rewriter_create(pack_info: BATPackInfo) -> None:
    assert pack_info.rewriter is None
    assert pack_info.reporter is not None

    from .submodules import path_rewriting_process

    # Bridge between the callbacks of BackgroundRewriter and BATReporter.
    def on_rewrite_done(
        request: path_rewriting_process.RewriteRequest, errormsg: str
    ) -> None:
        if errormsg:
            pack_info.reporter.on_rewrite_error(
                request.blendfile, request.path_in_pack, errormsg
            )
        else:
            pack_info.reporter.on_rewrite_done(request.blendfile, request.path_in_pack)

    def on_callback_error(
        request: path_rewriting_process.RewriteRequest, errormsg: str, ex: Exception
    ) -> None:
        # This error means the on_rewrite_done() callback itself caused an exception. That's a bug.
        raise RuntimeError(f"Callback error: {request=}  {errormsg=}  {ex=}")

    # Start the background process.
    bgrewriter = path_rewriting_process.BackgroundRewriter(on_callback_error)
    bgrewriter.start()
    pack_info.rewriter = bgrewriter

    # Queue up all files that need rewriting.
    for abs_path in pack_info.blendfiles_to_rewrite:
        file_info = pack_info.deps_repo.file_infoes[abs_path]

        # Only perform path rewriting when the file actually exists. It's
        # definitely possible for a blend file to refer to missing files.
        if not abs_path.exists():
            pack_info.reporter.on_missing_file(abs_path, file_info.relpath_in_pack)
            continue

        bgrewriter.queue_rewrite(
            abs_path,
            file_info.relpath_in_pack,
            file_info.rewrite_rules,
            file_info.rewritten_file_path,
            on_rewrite_done=on_rewrite_done,
        )

    # This is enough work for the 'create' step.


def _copy_next_file(pack_info: BATPackInfo) -> bool:
    """Copy a file to the farm.

    Returns whether there are still more files to copy.

    NOTE: this is a destructive call, as it 'eats up' one entry from
    `pack_info.deps_repo.file_infoes`.
    """

    # Determine which file to copy.
    source_path, file_info = pack_info.deps_repo.file_infoes.popitem()
    if file_info.rewritten_file_path is not None:
        source_path = file_info.rewritten_file_path

    # Copy the file there via the callback function.
    pack_info.copy_file(source_path, file_info.relpath_in_pack)

    return bool(pack_info.deps_repo.file_infoes)
