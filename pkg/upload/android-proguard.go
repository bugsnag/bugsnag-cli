package upload

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/bugsnag/bugsnag-cli/pkg/android"
	"github.com/bugsnag/bugsnag-cli/pkg/log"
	"github.com/bugsnag/bugsnag-cli/pkg/options"
	"github.com/bugsnag/bugsnag-cli/pkg/server"
	"github.com/bugsnag/bugsnag-cli/pkg/utils"
)

// ProcessAndroidProguard processes and uploads Android Proguard mapping files.
//
// This function locates the Proguard mapping file(s) from given paths or directories,
// extracts metadata from AndroidManifest.xml if needed, compresses the mapping file,
// and uploads it.
//
// Parameters:
//   - options: CLI options containing upload configuration and metadata.
//   - logger: Logger instance for debug/info/error output.
//
// Returns:
//   - error: non-nil if any step fails during processing or uploading.
func ProcessAndroidProguard(options options.CLI, logger log.Logger) error {
	proguardOptions := options.Upload.AndroidProguard

	var mappingFile string
	var err error

	for _, path := range proguardOptions.Path {
		if utils.IsDir(path) {
			// Expect mapping files under <path>/app/build/outputs/mapping (R8/ProGuard)
			// or <path>/app/build/outputs/dexguard/mapping[/apk|/bundle] (DexGuard)
			mappingPath := findMappingDirectory(path, proguardOptions.Variant)

			if mappingPath == "" {
				return fmt.Errorf("unable to find the mapping directory in %s", path)
			}
			logger.Debug(fmt.Sprintf("Using mapping directory: %s", mappingPath))

			// Determine build variant if not specified
			if proguardOptions.Variant == "" {
				proguardOptions.Variant, err = android.GetVariantDirectory(mappingPath)
				if err != nil {
					return err
				}
			}

			// Compose full path to mapping.txt for the variant
			mappingFile = filepath.Join(mappingPath, proguardOptions.Variant, "mapping.txt")

			if !utils.FileExists(mappingFile) {
				return fmt.Errorf("unable to find mapping file in the specified project directory")
			}

			// Attempt to locate AndroidManifest.xml for the variant if not set
			if proguardOptions.AppManifest == "" {
				appBuildPath := filepath.Join(path, "app", "build")
				proguardOptions.AppManifest = android.FindAndroidManifest(appBuildPath, proguardOptions.Variant, logger)
			}

		} else {
			// If a file path is specified directly, use it as the mapping file
			mappingFile = path

			// Try to find manifest and variant if missing
			if proguardOptions.AppManifest == "" && proguardOptions.Variant == "" {
				if appBuildPath := findBuildDirectory(path); appBuildPath != "" {
					proguardOptions.AppManifest = android.FindAndroidManifest(appBuildPath, proguardOptions.Variant, logger)
				}
			}
		}

		// Read manifest for missing metadata: API key, application ID, build UUID, version code/name
		if proguardOptions.AppManifest != "" && (options.ApiKey == "" || proguardOptions.ApplicationId == "" || proguardOptions.BuildUuid == "" || proguardOptions.VersionCode == "" || proguardOptions.VersionName == "") {
			logger.Debug("Reading data from AndroidManifest.xml")
			manifestData, err := android.ParseAndroidManifestXML(proguardOptions.AppManifest)
			if err != nil {
				logger.Warn(fmt.Sprintf("Unable to read AndroidManifest.xml: %s", err.Error()))
			} else {
				if options.ApiKey == "" {
					for _, metaData := range manifestData.Application.MetaData {
						if metaData.Name == "com.bugsnag.android.API_KEY" {
							options.ApiKey = metaData.Value
							break
						}
					}
					if options.ApiKey != "" {
						logger.Debug(fmt.Sprintf("Using %s as API key from AndroidManifest.xml", options.ApiKey))
					}
				}

				if proguardOptions.ApplicationId == "" {
					proguardOptions.ApplicationId = manifestData.ApplicationId
					if proguardOptions.ApplicationId != "" {
						logger.Debug(fmt.Sprintf("Using %s as application ID from AndroidManifest.xml", proguardOptions.ApplicationId))
					}
				}

				if proguardOptions.NoBuildUuid {
					proguardOptions.BuildUuid = ""
					logger.Info("No build ID will be used")
				} else if proguardOptions.BuildUuid == "" {
					for _, metaData := range manifestData.Application.MetaData {
						if metaData.Name == "com.bugsnag.android.BUILD_UUID" {
							proguardOptions.BuildUuid = metaData.Value
							break
						}
					}

					if len(proguardOptions.DexFiles) == 0 && proguardOptions.Variant != "" {
						proguardOptions.DexFiles = android.FindVariantDexFiles(mappingFile, proguardOptions.Variant)
					}

					if proguardOptions.BuildUuid == "" && len(proguardOptions.DexFiles) > 0 {
						safeDexFile, err := android.GetDexFiles(proguardOptions.DexFiles)
						if err != nil {
							return err
						}

						signature, err := android.GetAppSignatureFromFiles(safeDexFile)
						if err != nil {
							return err
						}

						proguardOptions.BuildUuid = fmt.Sprintf("%x", signature)

						if proguardOptions.BuildUuid != "" {
							logger.Debug(fmt.Sprintf("Using %s as build ID from classes.dex", proguardOptions.BuildUuid))
						}
					} else {
						logger.Debug(fmt.Sprintf("Using %s as build UUID from AndroidManifest.xml", proguardOptions.BuildUuid))
					}
				}

				if proguardOptions.VersionCode == "" {
					proguardOptions.VersionCode = manifestData.VersionCode
					if proguardOptions.VersionCode != "" {
						logger.Debug(fmt.Sprintf("Using %s as version code from AndroidManifest.xml", proguardOptions.VersionCode))
					}
				}

				if proguardOptions.VersionName == "" {
					proguardOptions.VersionName = manifestData.VersionName
					if proguardOptions.VersionName != "" {
						logger.Debug(fmt.Sprintf("Using %s as version name from AndroidManifest.xml", proguardOptions.VersionName))
					}
				}
			}
		}

		logger.Info(fmt.Sprintf("Compressing %s", mappingFile))

		// Compress mapping file with gzip
		outputFile, err := utils.GzipCompress(mappingFile)
		if err != nil {
			return err
		}

		uploadOptions, err := utils.BuildAndroidProguardUploadOptions(proguardOptions.ApplicationId, proguardOptions.VersionName, proguardOptions.VersionCode, proguardOptions.BuildUuid, proguardOptions.Overwrite)

		if err != nil {
			return err
		}

		// Prepare file upload data
		fileFieldData := make(map[string]server.FileField)
		fileFieldData["proguard"] = server.LocalFile(outputFile)

		// Attempt upload to Bugsnag API
		err = server.ProcessFileRequest(
			options.ApiKey,
			"/proguard",
			uploadOptions,
			fileFieldData,
			outputFile,
			options,
			logger,
		)

		// Retry at base endpoint if 404 received
		if err != nil && strings.Contains(err.Error(), "404 Not Found") {
			logger.Debug("Retrying upload for proguard at base endpoint")
			err = server.ProcessFileRequest(
				options.ApiKey,
				"",
				uploadOptions,
				fileFieldData,
				outputFile,
				options,
				logger,
			)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

// findMappingDirectory returns the directory holding per-variant mapping files within an
// Android project directory, or "" if none exists. The standard R8/ProGuard location
// (app/build/outputs/mapping) is preferred, then the DexGuard locations. DexGuard writes
// either app/build/outputs/dexguard/mapping/<variant> or, in some setups, adds an apk/bundle
// level (app/build/outputs/dexguard/mapping/apk/<variant>), so the apk/bundle directories are
// checked before their parent, which would otherwise be mistaken for a variant directory.
//
// If variant is set, the first candidate holding <variant>/mapping.txt wins; otherwise (or
// if none does) the first candidate that exists is returned.
func findMappingDirectory(projectPath string, variant string) string {
	outputsPath := filepath.Join(projectPath, "app", "build", "outputs")
	dexguardPath := filepath.Join(outputsPath, "dexguard", "mapping")
	candidates := []string{
		filepath.Join(outputsPath, "mapping"),
		filepath.Join(dexguardPath, "apk"),
		filepath.Join(dexguardPath, "bundle"),
		dexguardPath,
	}

	if variant != "" {
		for _, candidate := range candidates {
			if utils.FileExists(filepath.Join(candidate, variant, "mapping.txt")) {
				return candidate
			}
		}
	}

	for _, candidate := range candidates {
		if utils.IsDir(candidate) {
			return candidate
		}
	}

	return ""
}

// findBuildDirectory walks up from a mapping file to find the enclosing Gradle "build"
// directory, e.g. build/outputs/mapping/<variant>/mapping.txt or
// build/outputs/dexguard/mapping/<variant>/mapping.txt. Returns "" if none is found.
func findBuildDirectory(mappingFile string) string {
	// mapping.txt sits at most this many levels below build/ (build/outputs/dexguard/mapping/apk/<variant>)
	const maxDepth = 6

	dir, err := filepath.Abs(filepath.Dir(mappingFile))
	if err != nil {
		return ""
	}

	for i := 0; i < maxDepth; i++ {
		if filepath.Base(dir) == "build" && utils.IsDir(filepath.Join(dir, "outputs")) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return ""
}
