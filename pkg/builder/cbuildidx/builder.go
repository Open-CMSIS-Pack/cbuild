/*
 * Copyright (c) 2024-2026 Arm Limited. All rights reserved.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

package cbuildidx

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	builder "github.com/Open-CMSIS-Pack/cbuild/v2/pkg/builder"
	"github.com/Open-CMSIS-Pack/cbuild/v2/pkg/errutils"
	log "github.com/Open-CMSIS-Pack/cbuild/v2/pkg/logger"
	utils "github.com/Open-CMSIS-Pack/cbuild/v2/pkg/utils"
	"github.com/hashicorp/go-version"
)

const NinjaVersion = "1.11.1"

type CbuildIdxBuilder struct {
	builder.BuilderParams
}

func (b CbuildIdxBuilder) HasImageOnlyAndExecutes() (bool, bool) {
	data, _ := utils.ParseCbuildIndexFile(b.InputFile)
	return data.BuildIdx.ImageOnly, len(data.BuildIdx.Executes) > 0
}

func (b CbuildIdxBuilder) getDirs(context string) (dirs builder.BuildDirs, err error) {
	if _, err := os.Stat(b.InputFile); os.IsNotExist(err) {
		return dirs, err
	}

	if b.Options.OutDir != "" {
		dirs.OutDir = b.Options.OutDir
	}

	if b.Options.Output != "" {
		dirs.IntDir = ""
		dirs.OutDir = ""
	}

	// parse cbuild-idx.yml file
	data, err := utils.ParseCbuildIndexFile(b.InputFile)
	if err != nil {
		return dirs, err
	}

	// cbuild2cmake generates cmake files under solution level tmp directory
	tmpDir := data.BuildIdx.TmpDir
	if len(tmpDir) == 0 {
		tmpDir = "tmp"
	}
	dirs.IntDir = filepath.Join(filepath.Dir(b.InputFile), tmpDir)

	if dirs.OutDir == "" {
		// get output directory from cbuild.yml file
		var cbuildFile string
		for _, cbuild := range data.BuildIdx.Cbuilds {
			if context == cbuild.Project+cbuild.Configuration {
				cbuildFile = cbuild.Cbuild
				break
			}
		}
		path := filepath.Dir(b.InputFile)
		cbuildFile = filepath.Join(path, cbuildFile)
		_, outDir, err := GetBuildDirs(cbuildFile)
		if err != nil {
			return dirs, err
		}

		dirs.OutDir = outDir
		if dirs.OutDir == "" {
			dirs.OutDir = "OutDir"
		}
		if !filepath.IsAbs(dirs.OutDir) {
			dirs.OutDir = filepath.Join(filepath.Dir(cbuildFile), dirs.OutDir)
		}
	}

	dirs.IntDir, _ = filepath.Abs(dirs.IntDir)
	dirs.OutDir, _ = filepath.Abs(dirs.OutDir)

	log.Debug("dirs.IntDir: " + dirs.IntDir)
	log.Debug("dirs.OutDir: " + dirs.OutDir)

	return dirs, err
}

func (b CbuildIdxBuilder) build() error {
	b.InputFile, _ = filepath.Abs(b.InputFile)
	b.InputFile = utils.NormalizePath(b.InputFile)

	_, err := utils.FileExists(b.InputFile)
	if err != nil {
		return err
	}

	vars, err := b.GetInternalVars()
	if err != nil {
		return err
	}

	env := utils.UpdateEnvVars(vars.BinPath, vars.EtcPath)
	vars.EtcPath = env.CompilerRoot

	if len(b.Options.Contexts) == 0 && b.BuildContext == "" {
		err = errutils.New(errutils.ErrNoContextFound)
		return err
	}

	dirs, err := b.getDirs(b.BuildContext)
	if err != nil {
		return err
	}

	// get image-only and executes presence
	b.ImageOnly, b.Executes = b.HasImageOnlyAndExecutes()
	if b.ImageOnly && !b.Executes {
		log.Info("image-only finished successfully!")
		return nil
	}

	// no CMake orchestration needed
	if b.Options.NoDatabase {
		log.Info("setup finished successfully!")
		return nil
	}

	if b.HasWestBuildContext() {
		// Check west setup
		err = utils.CheckWestSetup()
		if err != nil {
			return err
		}
	}

	if vars.CmakeBin == "" {
		err = errutils.New(errutils.ErrBinaryNotFound, "cmake", "")
		return err
	}

	args := []string{b.InputFile}
	if b.Options.UseContextSet {
		args = append(args, "--context-set")
	}
	if b.Options.Debug {
		args = append(args, "--debug")
		log.Debug("cbuild2cmake command: " + vars.Cbuild2cmakeBin + " " + strings.Join(args, " "))
	}

	//nolint:staticcheck // intentional logic for clarity
	_, err = b.Runner.ExecuteCommand(vars.Cbuild2cmakeBin, !(b.Options.Debug || b.Options.Verbose), args...)
	if err != nil {
		return err
	}
	if _, err := os.Stat(dirs.IntDir + "/CMakeLists.txt"); errors.Is(err, os.ErrNotExist) {
		return err
	}

	if b.Options.Generator == "" {
		b.Options.Generator = "Ninja"
		if vars.NinjaBin == "" {
			err = errutils.New(errutils.ErrBinaryNotFound, "ninja", "")
			return err
		}
	}

	// CMake configuration command
	args = []string{"-G", b.Options.Generator, "-S", dirs.IntDir, "-B", dirs.IntDir}
	if b.Options.Debug {
		log.Debug("cmake configuration command: " + vars.CmakeBin + " " + strings.Join(args, " "))
	}

	//nolint:staticcheck // intentional logic for clarity
	_, err = b.Runner.ExecuteCommand(vars.CmakeBin, !(b.Options.Debug || b.Options.Verbose), args...)
	if err != nil {
		return err
	}

	// image-only 'executes' setup stops here
	if b.Setup && b.ImageOnly {
		log.Info("image-only setup finished successfully!")
		return nil
	}

	// CMake build target(s) command
	args = []string{"--build", dirs.IntDir, "-j", fmt.Sprintf("%d", b.Options.Jobs)}

	var buildTarget string
	if b.Options.Target != "" {
		buildTarget = b.Options.Target
		args = append(args, "--target", buildTarget)
	} else if b.Setup {
		args = append(args, "--target", strings.ReplaceAll(b.BuildContext, " ", "_")+"-database")
	} else if b.ImageOnly {
		args = append(args, "--target all")
	} else if b.BuildContext != "" {
		buildTarget = strings.ReplaceAll(b.BuildContext, " ", "_")
		args = append(args, "--target", buildTarget)
	}

	//nolint:staticcheck // intentional logic for clarity
	if b.Options.Generator == "Ninja" && !(b.Options.Debug || b.Options.Verbose || b.Options.BuildCommands) {
		isVersionGreaterorEqual, err := b.validateNinjaVersion(NinjaVersion)
		if err != nil {
			return err
		}

		if isVersionGreaterorEqual {
			args = append(args, "--", "--quiet")
		} else {
			log.Warn(errutils.WarnNinjaVersion)
		}
	}

	if !b.Setup && !b.ImageOnly {
		// Get selected toolchain info from context specific toolchain.cmake
		toolchainFilePath := filepath.Join(dirs.IntDir, buildTarget, "toolchain.cmake")
		usedToolchainInfo := utils.ParseAndFetchToolchainInfo(toolchainFilePath)

		if usedToolchainInfo != "" {
			// Show selected toolchain info used for build process
			utils.LogStdMsg(usedToolchainInfo)
		}
	}

	if b.Options.Debug {
		log.Debug("cmake build command: " + vars.CmakeBin + " " + strings.Join(args, " "))
	}

	_, err = b.Runner.ExecuteCommand(vars.CmakeBin, false, args...)
	if err != nil {
		return err
	}

	isWest, westInfo := b.GetWestBuildInfo()
	isCMake, cmakeInfo := b.GetCMakeBuildInfo()

	if isWest {
		// Add west files references to cbuild files
		for _, info := range westInfo {
			err = utils.AddWestFilesToCbuild(info)
			if err != nil {
				return err
			}
		}
	}
	if isCMake {
		for _, info := range cmakeInfo {
			if err = utils.AddCMakeFilesToCbuild(info); err != nil {
				return err
			}
		}
	}

	if b.ImageOnly {
		log.Info("image-only executes finished successfully!")
		return nil
	}

	log.Info("build finished successfully!")
	return nil
}

func (b CbuildIdxBuilder) Build() (err error) {
	if err = b.build(); err != nil {
		log.Error(err)
	}
	return err
}

func (b CbuildIdxBuilder) Clean() error {
	// dummy method
	return nil
}

func (b CbuildIdxBuilder) validateNinjaVersion(refVersion string) (bool, error) {
	// Fetch installed version of ninja
	version, err := b.getNinjaVersion()
	if err != nil {
		return false, err
	}

	// Compare with fixed 1.11.1 version
	result, err := b.compareVersions(version, refVersion)
	if err != nil {
		return false, err
	}

	// Installed ninja version is lesser
	if result == -1 {
		return false, nil
	}

	// Installed version is greater or equal
	return true, nil
}

// Retrieves ninja version
func (b CbuildIdxBuilder) getNinjaVersion() (string, error) {
	versionStr, err := b.Runner.ExecuteCommand("ninja", true, "--version")
	if err != nil {
		return "", errutils.New(errutils.ErrBinaryNotFound, "ninja", "")
	}

	re := regexp.MustCompile(`^[\d]+.[\d+]+.[\d+]`)
	version := re.FindString(versionStr)
	if version == "" {
		return "", errutils.New(errutils.ErrNinjaVersionNotFound)
	}
	return version, nil
}

// Compare compares this version to another version. This
// returns -1, 0, or 1 if this version is smaller, equal,
// or larger than the other version, respectively
// or error when invalid input
func (b CbuildIdxBuilder) compareVersions(v1, v2 string) (int, error) {
	version1, err := version.NewSemver(v1)
	if err != nil {
		return 0, err
	}
	version2, err := version.NewSemver(v2)
	if err != nil {
		return 0, err
	}

	return version1.Compare(version2), nil
}

func (b CbuildIdxBuilder) HasWestBuildContext() bool {
	cbuildIdxData, _ := utils.ParseCbuildIndexFile(b.InputFile)
	for _, cbuild := range cbuildIdxData.BuildIdx.Cbuilds {
		context := cbuild.Project + cbuild.Configuration
		if cbuild.West && (b.BuildContext == "" || b.BuildContext == context) {
			return true
		}
	}
	return false
}

func (b CbuildIdxBuilder) GetWestBuildInfo() (bool, []utils.WestBuildInfo) {
	var westInfoCollection []utils.WestBuildInfo
	basePath := filepath.Dir(b.InputFile)
	cbuildIdxData, _ := utils.ParseCbuildIndexFile(b.InputFile)
	for _, cbuild := range cbuildIdxData.BuildIdx.Cbuilds {
		if !cbuild.West {
			continue
		}
		context := cbuild.Project + cbuild.Configuration
		var info utils.WestBuildInfo
		info.Cbuild = filepath.Join(basePath, cbuild.Cbuild)
		cbuildData, _ := utils.ParseCbuildFile(info.Cbuild)
		info.OutDir = filepath.ToSlash(filepath.Join(filepath.Dir(info.Cbuild), cbuildData.Build.OutputDirs.Outdir))
		info.AppPath = filepath.ToSlash(filepath.Join(filepath.Dir(info.Cbuild), cbuildData.Build.West.AppPath))
		info.CbuildData = cbuildData
		compileCommands := filepath.Join(info.OutDir, "compile_commands.json")
		isCurrentContext := b.BuildContext == "" || b.BuildContext == context
		if _, err := os.Stat(compileCommands); isCurrentContext || err == nil {
			westInfoCollection = append(westInfoCollection, info)
		}
	}
	if len(westInfoCollection) == 0 {
		return false, nil
	}
	return true, westInfoCollection
}

func (b CbuildIdxBuilder) GetCMakeBuildInfo() (bool, []utils.CMakeBuildInfo) {
	var cmakeInfoCollection []utils.CMakeBuildInfo
	basePath := filepath.Dir(b.InputFile)
	cbuildIdxData, _ := utils.ParseCbuildIndexFile(b.InputFile)
	for _, cbuild := range cbuildIdxData.BuildIdx.Cbuilds {
		if !cbuild.CMake {
			continue
		}
		context := cbuild.Project + cbuild.Configuration
		info := utils.CMakeBuildInfo{
			Cbuild: filepath.Join(basePath, cbuild.Cbuild),
		}
		cbuildData, _ := utils.ParseCbuildFile(info.Cbuild)
		outDir := cbuildData.Build.OutputDirs.Outdir
		if preset := cbuildData.Build.CMake.Preset; preset != nil && preset.ResolvedBinaryDir != "" {
			outDir = preset.ResolvedBinaryDir
		}
		info.OutDir = filepath.ToSlash(utils.ResolveCbuildPath(info.Cbuild, outDir))
		compileCommands := filepath.Join(info.OutDir, "compile_commands.json")
		isCurrentContext := b.BuildContext == "" || b.BuildContext == context
		if _, err := os.Stat(compileCommands); isCurrentContext || err == nil {
			cmakeInfoCollection = append(cmakeInfoCollection, info)
		}
	}
	if len(cmakeInfoCollection) == 0 {
		return false, nil
	}
	return true, cmakeInfoCollection
}
