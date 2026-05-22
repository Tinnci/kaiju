# Sims 2 Migration Plan

## Focused Goal

Objective:

- Establish the forked Kaiju repository as the target runtime foundation for the Sims 2 rewrite without losing the current Zig implementation.

Scope:

- Preserve the Zig repository as the reference implementation.
- Port proven Sims 2 data semantics into Go packages under Kaiju.
- Use Kaiju's `engine.Host`, entity hierarchy, retained UI system, asset database interfaces, and Vulkan renderer as the runtime foundation.

Non-goals:

- Do not translate Zig line-for-line into Go.
- Do not preserve the Zig WebGPU renderer or Dear ImGui tooling as runtime dependencies.
- Do not move every subsystem in one commit.
- Do not mix Sims 2 game data into Kaiju engine core when it belongs in a game/runtime layer.

Deliverables:

- Fork and local clone of `KaijuEngine/kaiju`.
- Migration boundary map from Sims2 Zig modules to Kaiju systems.
- First implementation slice that can be built and tested independently.

Verification:

- Current Sims2 Zig code remains committed in its own repository.
- Kaiju fork has a clean branch for migration work.
- Each ported subsystem gets Go unit tests or a Kaiju integration test.

Completion evidence:

- Sims2 Zig reference commit: `c5ca757 Save current Zig engine state`.
- Kaiju fork: `https://github.com/Tinnci/kaiju`.
- Local Kaiju checkout: `C:\Games\The Sims 2 Legacy Collection\kaiju`.

## Repository Roles

- `sims2-zig`: reference engine and parser behavior. Keep this as the truth source until each subsystem is proven in Kaiju.
- `kaiju`: target engine fork. Keep upstream Kaiju changes recognizable and put Sims 2-specific code in a separate package layer.

## Target Package Layout

Start with a Sims 2 package tree under `src/games/sims2/`:

```text
src/games/sims2/
  formats/        DBPF, QFS, UIIMG, UILAYOUT, STR, BHAV, TTAB, SLOT ports.
  assets/         Installed game-root detection, package indexing, resource lookup.
  world/          Single source of truth for selected neighborhood, lot, family, sims, objects.
  ui/             UILAYOUT compatibility runtime mapped onto Kaiju UI elements.
  simantics/      VM, primitive registry, scheduler-facing context.
  objects/        OBJD/ObjectDefinition, TTAB/SLOT, object factory.
  runtime/        Game flow controllers and loading stages.
  rendering/      Sims 2 scene adapters that emit Kaiju entities/drawings.
```

Keep generic changes to Kaiju core small. Prefer adapters first; promote code into engine core only when it is clearly reusable outside Sims 2.

## Module Mapping

| Sims2 Zig module | Kaiju target | Migration rule |
| --- | --- | --- |
| `src/formats/` | `src/games/sims2/formats/` | Port parser logic first. Keep binary parsing independent from Kaiju renderer/UI. |
| `src/assets/database.zig` | `src/games/sims2/assets/` | Preserve exact diagnostics: stage, path, type/group/instance. Integrate with Kaiju `engine/assets.Database` only after package indexing works. |
| `src/world/` | `src/games/sims2/world/` | Port command/state tests before wiring UI. |
| `src/runtime/game_flow.zig` and `src/ui/flow/` | `src/games/sims2/runtime/` | Keep flow logic as Go state/controllers. UI events should call commands, not mutate world directly. |
| `src/runtime/ui_runtime.zig` | `src/games/sims2/ui/` | Convert UILAYOUT widgets into Kaiju `engine/ui` elements. Use Kaiju markup only for new tooling, not for legacy layout compatibility. |
| `src/render/` | `src/games/sims2/rendering/` plus Kaiju `rendering` APIs | Replace WebGPU concepts with Kaiju entities, meshes, textures, materials, and drawings. Do not port WebGPU abstractions. |
| `src/vm/` | `src/games/sims2/simantics/` | Port VM as engine-independent Go logic. Primitive side effects should go through world commands/events. |
| `src/objects/` | `src/games/sims2/objects/` | Port object definitions and runtime resources after DBPF/IFF resource lookup is stable. |
| CLI tools in `src/main.zig` | Go `cmd` or package tests under Sims2 layer | Start with unit tests; add command-line tools once parser packages are stable. |

## First Migration Slices

1. Package parser foundation:
   - Port DBPF and QFS.
   - Add synthetic package tests matching the Zig tests.
   - Add a small CLI or test helper that can list real `ui.package` entries.

2. UI asset verification:
   - Port UIIMG and UILAYOUT reference extraction.
   - Recreate the main-menu UIIMG verifier against real `EP9` and `Base` `ui.package` files.
   - Match the Zig verifier's unresolved/decode-failed ref output.

3. Asset database:
   - Port game-root detection and `ui.package` discovery.
   - Preserve cross-package UIIMG preload semantics.
   - Keep diagnostics structured.

4. Kaiju UI bridge:
   - Convert a decoded main-menu UILAYOUT into Kaiju `engine/ui` panels/images.
   - Treat unresolved images as diagnostics, not production rectangles.

5. World and flow:
   - Port world selection state and game flow commands.
   - Hook Kaiju UI events to flow commands.

6. Scene/runtime:
   - Port neighborhood/lot loading into staged loaders.
   - Emit Kaiju entities/drawings rather than WebGPU render graph nodes.

## Verification Gates

For each slice:

- Run existing Sims2 Zig tests before changing behavior in the reference repo.
- Add Go tests in the Kaiju fork for the ported behavior.
- Compare real installed package reports against the Zig CLI output.
- Keep `go test` scope narrow when Vulkan/C dependencies are unavailable.

Suggested early commands:

```powershell
cd "C:\Games\The Sims 2 Legacy Collection\sims2-zig"
zig build test
zig build

cd "C:\Games\The Sims 2 Legacy Collection\kaiju\src"
go test ./games/sims2/...
```

Full Kaiju editor build still requires Go 1.25+, C tooling, Vulkan SDK, and native dependency libraries or submodules.
