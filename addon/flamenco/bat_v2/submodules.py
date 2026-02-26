from typing import TYPE_CHECKING

if TYPE_CHECKING:
    # When type-checking, BAT should be importable.
    from blender_asset_tracer import file_usage, path_rewriting, path_rewriting_process
else:
    # At runtime, some trickery is necessary to load BAT from the bundled wheel file, without making
    # it available in `sys.modules` (to prevent interaction with other add-ons).
    from .. import wheels

    # Load all the submodules we need from BAT in one go.
    _bat_modules = wheels.load_wheel(
        "blender_asset_tracer",
        ("file_usage", "path_rewriting", "path_rewriting_process"),
    )
    bat_toplevel, file_usage, path_rewriting, path_rewriting_process = _bat_modules
