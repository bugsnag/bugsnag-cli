# Changelog

## [3.10.9] - 2026-12-11

### Fixed

- `upload android-proguard` now finds DexGuard mapping files at `app/build/outputs/dexguard/mapping/<variant>/mapping.txt` when given a project directory, and locates `AndroidManifest.xml` for mapping files in DexGuard's output directories. [#317](https://github.com/bugsnag/bugsnag-cli/pull/317)

## [3.10.8] - 2026-12-04

### Fixed

- `upload unity-android` and `upload android-ndk` now continue past a failed symbol file and report all failures at the end. IL2CPP line mappings are no longer skipped when an unrelated library fails. [#312](https://github.com/bugsnag/bugsnag-cli/pull/312)
- `upload dart` now supports the Mach-O iOS symbol files produced by newer Flutter versions, which previously failed with `bad magic number`. [#300](https://github.com/bugsnag/bugsnag-cli/issues/300)
- `upload dart` now returns an error instead of crashing when it can't read a UUID from the iOS app binary. [#300](https://github.com/bugsnag/bugsnag-cli/issues/300)

## [3.10.7] - 2026-10-08

### Security

- Fix security vulnerabilities in the indirect and direct Go dependencies golang.org/x/text and golang.org/x/sys, by upgrading them to patched versions.

## [3.10.6] - 2026-09-03

### Security

- Bump Go toolchain version from 1.26.3 to 1.26.6 to address CVE-2026-39821 and CVE-2026-56859

## [3.10.5] - 2026-08-21

### Fixed

fix: normalize --project-root before dSYM upload

| Input | Result |
|---|---|
| `/path/to/project/` | `/path/to/project` (trailing slash stripped) |
| `/path//to/project` | `/path/to/project` (double slash collapsed) |
| `path/to/project` | `/path/to/project` (leading `/` added) |
| `./` or `.` or `../..` | Resolved to absolute path via `filepath.Abs` |
| *(empty)* | No `projectRoot` sent |
| Path > 1024 chars | Hard error, upload blocked |


## [3.10.4] - 2026-07-22

### Security

- Bump Go toolchain version from 1.26.1 to 1.26.3.
- Bump TypeScript version in the JS wrapper package from 6.0.2 to 7.0.2.


## [3.10.3] - 2026-06-22

### Fixed

- Correctly handle capitalization in fallback AndroidManifest.xml search path (e.g., processStagingReleaseManifest) to support case-sensitive filesystems like Linux/Alpine. Previously, the search used incorrect capitalization, causing manifest detection to fail on some systems.
- Fix a project root path related issue to upload dysm file.[#292](https://github.com/bugsnag/bugsnag-cli/pull/292)

## [3.10.2] - 2026-06-03

### Added

- Support auto-discovery of hidden source maps (e.g., Vite with `sourcemaps: 'hidden'`) by falling back to `.map` suffix matching when no `sourceMappingURL` comment is found in bundle files. [#285](https://github.com/bugsnag/bugsnag-cli/issues/285)

### Security

- Bump esbuild to 0.25.0 to address CORS misconfiguration vulnerability in dev server.[#287](https://github.com/bugsnag/bugsnag-cli/pull/287)

## [3.10.1] - 2026-04-23

### Fixed

- Resolve API key parsing issue in Android Manifest; when multiple meta-data entries exist. [#281](https://github.com/bugsnag/bugsnag-cli/pull/281)


## [3.10.0] - 2026-03-31

### Changed

- Refactor JS source map uploads to scan bundle files and extract the sourceMappingURL comment to find the corresponding `.map` file [#273](https://github.com/bugsnag/bugsnag-cli/pull/273)

### Fixed

- Log a DEBUG message rather than error when we can't find a Xcode archive for React Native iOS. [#276](https://github.com/bugsnag/bugsnag-cli/pull/276)
- Fixed upload failures when using `--retries` option by rebuilding HTTP requests for each retry attempt, preventing "ContentLength with Body length 0" errors. [#277](https://github.com/bugsnag/bugsnag-cli/pull/277)

## [3.9.0] - 2026-03-11

### Added

- Add `--exclude` option to all upload commands to exclude files matching specific patterns. Supports wildcards like `*.map` for file extensions, exact filenames, and substring matching for paths (e.g., `node_modules`, `/dist/`). [#269](https://github.com/bugsnag/bugsnag-cli/pull/269)

### Changed

- Configure HTTP client to use HTTP/1.1 instead of HTTP/2 for all upload and build API requests. [#270](https://github.com/bugsnag/bugsnag-cli/pull/270)

## [3.8.0] - 2026-03-03

### Changed

- Changed AndroidManifest.xml handling for Android-related uploads (NDK, Proguard, and React Native Android) to not error when the manifest file cannot be found or read. [#264](https://github.com/bugsnag/bugsnag-cli/pull/264)

- Add support for aarch64 in the install scripts [#260](https://github.com/bugsnag/bugsnag-cli/pull/260)

## [3.7.0] - 2026-01-19

### Changed

- Update the logic and order when checking for empty dSYMS and missing DWARF information for dSYM uploads. [#256](https://github.com/bugsnag/bugsnag-cli/pull/256)

## [3.6.1] - 2026-01-07

### Fixed

- Fix proxy support in the Node package by replacing proxy-agent with undici.ProxyAgent. [#254](https://github.com/bugsnag/bugsnag-cli/pull/254)

## [3.6.0] - 2026-01-06

### Changed

- Updated the logic for the `upload js` command to ignore the top level `node_modules` directory when processing source maps. [#251](https://github.com/bugsnag/bugsnag-cli/pull/251)
- Add proxy support to the NPM package. [#252](https://github.com/bugsnag/bugsnag-cli/pull/252)
- Add a fallback path for AndroidManifest.xml when processing Android related uploads (Proguard, NDK and React Native) [#249](https://github.com/bugsnag/bugsnag-cli/pull/249)

## [3.5.1] - 2025-11-13

### Changed

- Update the default URLs for the secondary endpoints [#244](https://github.com/bugsnag/bugsnag-cli/pull/244)

## [3.5.0] - 2025-11-12

### Added

- Add support for uploading React Native Sourcemaps outside of Android or iOS builds [#241](https://github.com/bugsnag/bugsnag-cli/pull/241)

### Changed

- `bugsnag-cli-placeholder` now throws an `Error` instead of just logging to the console. This immediately stops execution and should return a stack trace if the CLI is not successfully installed [#239](https://github.com/bugsnag/bugsnag-cli/pull/239)

## [3.4.1] - 2025-09-30

### Fixed 

- Ensure that we handle `CodeBundleId` for the `upload js` command correctly [#234](https://github.com/bugsnag/bugsnag-cli/pull/234)

## [3.4.0] - 2025-09-12

### Added

- Add support for uploading Linux C/C++ symbol files [#232](https://github.com/bugsnag/bugsnag-cli/pull/232)

## [3.3.2] - 2025-09-01

### Fixed

- Ensure the value passed to `--plist` for the `xcode-archive` command is correctly parsed [#231](https://github.com/bugsnag/bugsnag-cli/pull/231)

### Changed

- Update the processing of the plist file for the xcode and dsym commands to use the `howett.net/plist` library [#231](https://github.com/bugsnag/bugsnag-cli/pull/231)

## [3.3.1] - 2025-08-27

### Fixed

- Add missing LineNumberMappings.json location for the Unity iOS command [#228](https://github.com/bugsnag/bugsnag-cli/pull/228)

## [3.3.0] - 2025-08-26

### Added

- Add support for uploading Unity il2cpp line mappings – allowing symbolication of C# code for Android and iOS platforms built with il2cpp [#224](https://github.com/bugsnag/bugsnag-cli/pull/224)
- Add a specific `unity-ios` command for .dSYM files generated by Unity builds [#224](https://github.com/bugsnag/bugsnag-cli/pull/224)

### Changed

- Improved the fetching of build ID's and Arch from elf files [#224](https://github.com/bugsnag/bugsnag-cli/pull/224)

### Fixed

- Remove the `--overwrite` option from the `dSYM` related commands as it is not used [#210](https://github.com/bugsnag/bugsnag-cli/pull/210)

## [3.2.1] - 2025-07-16

### Changed

- Improve (non-AAB) Android NDK file processing to avoid name clashes and ensure that all architectures are uploaded [#220](https://github.com/bugsnag/bugsnag-cli/pull/220)

## [3.2.0] - 2025-07-02

- Set default endpoints based on API key [#214](https://github.com/bugsnag/bugsnag-cli/pull/214)
- Add minimum node version to the NPM package [#217](https://github.com/bugsnag/bugsnag-cli/pull/217)

### Fixed

- Ensure that the`--metadata` accepts key=value,key=value [#216](https://github.com/bugsnag/bugsnag-cli/pull/216)

## [3.1.1] - 2025-05-14

### Fixed

- Ensure that the CLI wrapper handles CLI flags with spaces in them [#205](https://github.com/bugsnag/bugsnag-cli/pull/205)

## [3.1.0] - 2025-05-12

### Added

- Add support for Linux ARM platforms [#202](https://github.com/bugsnag/bugsnag-cli/pull/202)

### Fixed

- Call the CLI directly rather than using NPX in the JS CLI wrapper [#201](https://github.com/bugsnag/bugsnag-cli/pull/201)

### Changed

- Convert the NPM package to TypeScript [#199](https://github.com/bugsnag/bugsnag-cli/pull/199)

## [3.0.1] - 2025-04-29

### Added
- Add TypeScript definitions to cli wrapper [#196](https://github.com/bugsnag/bugsnag-cli/pull/196)

### Fixed
- Update the command referenced in the missing bundle error message [#195](https://github.com/bugsnag/bugsnag-cli/pull/195)

## [3.0.0] - 2025-04-07

This major release includes some breaking changes – please see our [Upgrading Guide](./UPGRADING.md) for full details.

### Added
- Ensure that the React Native iOS command works with Xcode archives by default [#176](https://github.com/bugsnag/bugsnag-cli/pull/176)
- Create build wrapper for the @bugsnag/cli node package [#186](https://github.com/bugsnag/bugsnag-cli/pull/186)
- dSYM Super command to handle both Xcode Archives and Builds [#182](https://github.com/bugsnag/bugsnag-cli/pull/182)
- Adds support for uploading breakpad .sym files [178](https://github.com/bugsnag/bugsnag-cli/pull/178)

### Fixed
- Update the path for AndroidManifest.xml in newer versions of RN [#176](https://github.com/bugsnag/bugsnag-cli/pull/176)
- Update how the `--project-root` is worked out for the `upload js` command [#187](https://github.com/bugsnag/bugsnag-cli/pull/187)
- Ensure we resolve the source path relative to the source map path for the JS command [#188](https://github.com/bugsnag/bugsnag-cli/pull/188)
- Preserve folder structure or the bundle URL during upload for the JS command [#189](https://github.com/bugsnag/bugsnag-cli/pull/189)

### Removed
- Remove the deprecated option `--fail-on-upload-error` [#191](https://github.com/bugsnag/bugsnag-cli/pull/191)

## [2.9.2] - 2025-02-11

### Fixed
- Get NDK version from the `source.properties` file when uploading NDK symbol files [#172](https://github.com/bugsnag/bugsnag-cli/pull/172)

## [2.9.1] - 2025-01-23

### Fixed
- Switch `js-yaml` to `yaml` for the NodeJS package [#168](https://github.com/bugsnag/bugsnag-cli/pull/168)

## [2.9.0] - 2025-01-20

### Added
- Add a wrapper for the `npm` package to interact with the BugSnag CLI [#161](https://github.com/bugsnag/bugsnag-cli/pull/161)
- Add support for `.so.*` files when processing NDK symbol files [#163](https://github.com/bugsnag/bugsnag-cli/pull/163)
- Add additional logging to the Android AAB upload command [#165](https://github.com/bugsnag/bugsnag-cli/pull/165)

## [2.8.0] - 2025-01-06

### Added
- Add the Xcode Archive Command to support the uploading of `xcarchive` files [#156](https://github.com/bugsnag/bugsnag-cli/pull/156)
- Rename the `dsym` upload command to `xcode-build` to better reflect its purpose. `dsym` will be removed in the next major release [#156](https://github.com/bugsnag/bugsnag-cli/pull/156)

## [2.7.0] - 2024-11-26

### Added
- Add the `--configuration` option to the `upload dsym` command [#154](https://github.com/bugsnag/bugsnag-cli/pull/154)

## [2.6.3] - 2024-11-26

### Added
- Default the `--project-root` to the current working directory for the `upload dsym` command [#148](https://github.com/bugsnag/bugsnag-cli/pull/148)

### Fixed
- Add the `--code-bundle-id` option to the `upload js` command [#150](https://github.com/bugsnag/bugsnag-cli/pull/150)

## [2.6.2] - 2024-10-17

### Fixed
- Ensure that the Node package is configured correctly so that `npx @bugsnag/cli` and `yarn bugsnag-cli` work as expected [#144](https://github.com/bugsnag/bugsnag-cli/pull/144)
- Replace the axios dependency with fetch to reduce package size [#145](https://github.com/bugsnag/bugsnag-cli/pull/145)

## [2.6.1] - 2024-09-18

### Fixed
- Ensure that only either `--code-bundle-id` or `--version-code`/`--version-name`/`--bundle-version` is passed to the upload API [#140](https://github.com/bugsnag/bugsnag-cli/pull/140)

## [2.6.0] - 2024-09-09

### Added
- Add React Native super command [#127](https://github.com/bugsnag/bugsnag-cli/pull/127)

### Fixed
- Allow spaces when processing and uploading dSYM files [#135](https://github.com/bugsnag/bugsnag-cli/pull/135)

## [2.5.0] - 2024-07-31

### Added
- Add support for JavaScript source maps [#121](https://github.com/bugsnag/bugsnag-cli/pull/121)

## [2.4.1] - 2024-07-17

### Fixed
- Ensure that extracted `.aab` files can be processed by the Android AAB upload function [#114](https://github.com/bugsnag/bugsnag-cli/pull/114)
- Hide `--upload-api-root-url` and `--build-api-root-url` flags in the general help output [#115](https://github.com/bugsnag/bugsnag-cli/pull/115)

## [2.4.0] - 2024-07-08

### Added
- Restrict input for the `--provider` option for `create-build` [#102](https://github.com/bugsnag/bugsnag-cli/pull/102)

### Fixed
- Ensure binary installation works correctly via PNPM and Yarn [#109](https://github.com/bugsnag/bugsnag-cli/pull/109)

## [2.3.0] - 2024-06-04

### Added
- Add the ability to set the log level via the `--log-level` flag [#103](https://github.com/bugsnag/bugsnag-cli/pull/103)
- Allow more flexible path searching when uploading NDK symbol files [#98](https://github.com/bugsnag/bugsnag-cli/pull/98)

### Fixed
- Fix the error message when `--version-name` is missing [#103](https://github.com/bugsnag/bugsnag-cli/pull/103)

## [2.2.0] - 2024-04-17

### Added
- `upload android-proguard` will now attempt to automatically locate the `classes.dex` files if no build-uuid or dex-files are found or specified [#92](https://github.com/bugsnag/bugsnag-cli/pull/92)
- Added the `--no-build-uuid` option to the `upload android-*` options [#92](https://github.com/bugsnag/bugsnag-cli/pull/92)
- Added `Windows_NT` to `supported-platforms.yml` [#95](https://github.com/bugsnag/bugsnag-cli/pull/95)

## [2.1.1] - 2023-03-22

### Fixed
- Ensure that the `--retries` flag is correctly passed to the Unity Android upload API. [#91](https://github.com/bugsnag/bugsnag-cli/pull/91)

## [2.1.0] - 2023-03-18

### Removed
- The `--fail-on-upload-error` option now has no affect: upload commands will now all return a non-zero exit code if the upload is unsuccessful. All 4xx and 5xx status codes from the upload API are treated as errors apart from duplicate files (409), which the command will not treat as an error case to allow re-run commands to succeed. [#95](https://github.com/bugsnag/bugsnag-cli/pull/90)

### Added

- Add support for React Native source maps for iOS [online docs](https://docs.bugsnag.com/build-integrations/bugsnag-cli/upload-rn-ios/)
- Add support for dSYM uploads for iOS [online docs](https://docs.bugsnag.com/build-integrations/bugsnag-cli/upload-dsym/)
- Allow `create build` to extract relevant information from a given Android manifest or AAB file. [#65](https://github.com/bugsnag/bugsnag-cli/pull/65)

### Fixed

- Ensure that `--ios-app-path` exists when passed as an option via the `upload dart` CLI. [#67](https://github.com/bugsnag/bugsnag-cli/pull/67)
- Ensure that uploads are retried when passing the `--retries=x` argument to the CLI. [#70](https://github.com/bugsnag/bugsnag-cli/pull/70)

## [2.0.0] - 2023-10-17

### Removed
- Remove deprecated (renamed) CLI options - `--version`, `--app-version`, `--app-version-code` and `--app-bundle-version`. [#52](https://github.com/bugsnag/bugsnag-cli/pull/52)

See [Upgrading Guide](./UPGRADING.md) for full details.

### Added

- Add support for Unity Android symbol files. [#56](https://github.com/bugsnag/bugsnag-cli/pull/56)
- Add `--version` flag to the command to retrieve the version of the installed CLI. [#51](https://github.com/bugsnag/bugsnag-cli/pull/51)
- Add `--dry-run` flag to all upload commands to validate but not upload source maps. [#54](https://github.com/bugsnag/bugsnag-cli/pull/54)
- Automatically generate a unique value for the `buildUUID` parameter from `.aab` files when not specified in the `AndroidManifest` or `--build-uuid` option. [#54](https://github.com/bugsnag/bugsnag-cli/pull/54)
- Add `--dex-files` flag to `upload android-proguard` to generate a unique value for the `buildUUID` from `classes.dex` files when uploading a `mapping.txt` [#61](https://github.com/bugsnag/bugsnag-cli/pull/61)

## [1.2.2] - 2023-07-11

### Added
- Do not modify the projects package.json when installing the CLI via NPM. [#50](https://github.com/bugsnag/bugsnag-cli/pull/50)
- Adjust `index.android.bundle` path checking for React Native Android to ensure that paths are tested correctly. [#49](https://github.com/bugsnag/bugsnag-cli/pull/49)

## [1.2.1] - 2023-07-03

### Added
- Allow non-standard variants when not providing the bundle path as a flag to the CLI. [#44](https://github.com/bugsnag/bugsnag-cli/pull/44)
- Add bundle path support for React Native 0.72. [#46](https://github.com/bugsnag/bugsnag-cli/pull/46)

## [1.2.0] - 2023-06-29

### Added
- Add support for installing the CLI via NPM - [#39](https://github.com/bugsnag/bugsnag-cli/pull/39)
- Move global `appVersion`, `appVersionCode` and `appBundleVersion` flags to sub commands for `dart` and `create-build` - [#41](https://github.com/bugsnag/bugsnag-cli/pull/41)
- Get values from Android AAB manifest via resource ID - [#41](https://github.com/bugsnag/bugsnag-cli/pull/41)

### Fixed
- Correct `buildUUID` name in server requests for Android Proguard - [#41](https://github.com/bugsnag/bugsnag-cli/pull/41)

## [1.1.1] -v2023-05-25

### Fixed
- Fix how we check for the AndroidManifest.xml file for Android AAB - [#37](https://github.com/bugsnag/bugsnag-cli/pull/37)

## [1.1.0] - 2023-05-10

### Added
Add support for:
- React Native source maps for Android - see our [online docs](https://docs.bugsnag.com/build-integrations/bugsnag-cli/upload-rn-android/)
- Android AAB files - see our [online docs](https://docs.bugsnag.com/build-integrations/bugsnag-cli/upload-android-aab/)
- Android NDK symbol files - see our [online docs](https://docs.bugsnag.com/build-integrations/bugsnag-cli/upload-android-ndk/)
- Android Proguard mapping files - see our [online docs](https://docs.bugsnag.com/build-integrations/bugsnag-cli/upload-android-proguard/)

Add the `create-build` command to provide extra information whenever you build, release, or deploy your application. - see our [online docs](https://docs.bugsnag.com/build-integrations/bugsnag-cli/create-build/)

## [1.0.0] - 2022-11-29
- Initial release with support for Dart symbol files – see our [online docs](https://docs.bugsnag.com/build-integrations/bugsnag-cli/upload-dart/).
