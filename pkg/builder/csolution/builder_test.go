/*
 * Copyright (c) 2023-2026 Arm Limited. All rights reserved.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

package csolution

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	builder "github.com/Open-CMSIS-Pack/cbuild/v2/pkg/builder"
	"github.com/Open-CMSIS-Pack/cbuild/v2/pkg/errutils"
	"github.com/Open-CMSIS-Pack/cbuild/v2/pkg/inittest"
	"github.com/Open-CMSIS-Pack/cbuild/v2/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testRoot = "../../../test"
const testDir = "csolution"

var configs inittest.TestConfigs

func init() {
	inittest.TestInitialization(testRoot, testDir)
	configs = inittest.GetTestConfigs(testRoot, testDir)
}

type RunnerMock struct{}

func (r RunnerMock) ExecuteCommand(program string, quiet bool, args ...string) (string, error) {
	if strings.Contains(program, "csolution") {
		switch args[0] {
		case "list":
			switch args[1] {
			case "contexts":
				return "test.Debug+CM0\r\ntest.Release+CM0", nil
			case "toolchains":
				return "AC5@5.6.7\nAC6@6.18.0\nGCC@11.2.1\nIAR@8.50.6\n", nil
			case "packs":
				return "ARM::test:0.0.1\r\nARM::test2:0.0.2", nil
			case "environment":
				return "CMSIS_PACK_ROOT=C:/Path/Packs\nCMSIS_COMPILER_ROOT=C:/Test/etc\n", nil
			}
		case "convert":
			return "", nil
		}
	} else if strings.Contains(program, "cbuildgen") {
	} else if strings.Contains(program, "cpackget") {
	} else if strings.Contains(program, "cmake") {
	} else if strings.Contains(program, "ninja") {
	} else if strings.Contains(program, "xmllint") {
	} else {
		return "", errutils.New(errutils.ErrInvalidCommand, program)
	}
	return "", nil
}

type RunnerMockWithArgCapture struct {
	capturedArgs []string
	output       string
	err          error
}

func (r *RunnerMockWithArgCapture) ExecuteCommand(program string, quiet bool, args ...string) (string, error) {
	r.capturedArgs = args
	return r.output, r.err
}

func TestListContexts(t *testing.T) {
	assert := assert.New(t)
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner:    RunnerMock{},
			InputFile: filepath.Join(testRoot, testDir, "TestSolution/test.csolution.yml"),
			InstallConfigs: utils.Configurations{
				BinPath: configs.BinPath,
				BinExtn: configs.BinExtn,
				EtcPath: configs.EtcPath,
			},
		},
	}

	t.Run("test list contexts", func(t *testing.T) {
		contexts, err := b.listContexts(true, false)
		assert.Nil(err)
		assert.Equal(2, len(contexts))
		assert.Equal("test.Debug+CM0", contexts[0])
		assert.Equal("test.Release+CM0", contexts[1])
	})

	t.Run("test list contexts with invalid path", func(t *testing.T) {
		binExtn := b.InstallConfigs.BinExtn
		b.InstallConfigs.BinExtn = "invalid_path"
		_, err := b.listContexts(true, false)
		b.InstallConfigs.BinExtn = binExtn
		assert.Error(err)
	})

	t.Run("test list contexts", func(t *testing.T) {
		err := b.ListContexts()
		assert.Nil(err)
	})

	t.Run("test list contexts with invalid path", func(t *testing.T) {
		binExtn := b.InstallConfigs.BinExtn
		b.InstallConfigs.BinExtn = "invalid_path"
		err := b.ListContexts()
		b.InstallConfigs.BinExtn = binExtn
		assert.Error(err)
	})

	t.Run("test list contexts with filter", func(t *testing.T) {
		b.Options.Filter = "test"
		contexts, err := b.listContexts(true, false)
		assert.Nil(err)
		assert.Equal(len(contexts), 2)
		assert.Equal("test.Debug+CM0", contexts[0])
		assert.Equal("test.Release+CM0", contexts[1])
	})

	t.Run("test list contexts with schema check", func(t *testing.T) {
		contexts, err := b.listContexts(true, false)
		assert.Nil(err)
		assert.Equal(len(contexts), 2)
		assert.Equal("test.Debug+CM0", contexts[0])
		assert.Equal("test.Release+CM0", contexts[1])
	})
}

func TestListToolchians(t *testing.T) {
	assert := assert.New(t)
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner:    RunnerMock{},
			InputFile: filepath.Join(testRoot, testDir, "test.csolution.yml"),
			InstallConfigs: utils.Configurations{
				BinPath: configs.BinPath,
				BinExtn: configs.BinExtn,
				EtcPath: configs.EtcPath,
			},
		},
	}

	t.Run("test list toochains", func(t *testing.T) {
		toolchains, err := b.listToolchains(true)
		assert.Nil(err)
		assert.Equal(len(toolchains), 4)
		assert.Equal("AC5@5.6.7", toolchains[0])
		assert.Equal("AC6@6.18.0", toolchains[1])
		assert.Equal("GCC@11.2.1", toolchains[2])
		assert.Equal("IAR@8.50.6", toolchains[3])
	})

	t.Run("test list toolchains with invalid path", func(t *testing.T) {
		binExtn := b.InstallConfigs.BinExtn
		b.InstallConfigs.BinExtn = "invalid_path"
		_, err := b.listToolchains(true)
		b.InstallConfigs.BinExtn = binExtn
		assert.Error(err)
	})

	t.Run("test list toolchains", func(t *testing.T) {
		err := b.ListToolchains()
		assert.Nil(err)
	})

	t.Run("test list toolchains with invalid path", func(t *testing.T) {
		binExtn := b.InstallConfigs.BinExtn
		b.InstallConfigs.BinExtn = "invalid_path"
		err := b.ListToolchains()
		b.InstallConfigs.BinExtn = binExtn
		assert.Error(err)
	})

	t.Run("test list toochains with filter", func(t *testing.T) {
		b.Options.Filter = "test"
		toolchains, err := b.listToolchains(true)
		assert.Nil(err)
		assert.Equal(len(toolchains), 4)
		assert.Equal("AC5@5.6.7", toolchains[0])
		assert.Equal("AC6@6.18.0", toolchains[1])
		assert.Equal("GCC@11.2.1", toolchains[2])
		assert.Equal("IAR@8.50.6", toolchains[3])
	})

	t.Run("test list toochains with schema check", func(t *testing.T) {
		toolchains, err := b.listToolchains(true)
		assert.Nil(err)
		assert.Equal(len(toolchains), 4)
		assert.Equal("AC5@5.6.7", toolchains[0])
		assert.Equal("AC6@6.18.0", toolchains[1])
		assert.Equal("GCC@11.2.1", toolchains[2])
		assert.Equal("IAR@8.50.6", toolchains[3])
	})
}

func TestListEnvironment(t *testing.T) {
	assert := assert.New(t)
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner: RunnerMock{},
			InstallConfigs: utils.Configurations{
				BinPath: configs.BinPath,
				BinExtn: configs.BinExtn,
				EtcPath: configs.EtcPath,
			},
		},
	}

	t.Run("test list environment", func(t *testing.T) {
		envConfigs, err := b.listEnvironment(true)
		assert.Nil(err)
		assert.Equal(len(envConfigs), 4)
		assert.Equal("CMSIS_PACK_ROOT=C:/Path/Packs", envConfigs[0])
		assert.Equal("CMSIS_COMPILER_ROOT=C:/Test/etc", envConfigs[1])
		assert.Regexp(`^cmake=([^\s]+)`, envConfigs[2])
		assert.Regexp(`^ninja=([^\s]+)`, envConfigs[3])
	})

	t.Run("test list environment fails to detect", func(t *testing.T) {
		// set empty install config, when cbuild is run standalone (without installation env)
		b.InstallConfigs = utils.Configurations{}
		envConfigs, err := b.listEnvironment(true)
		assert.Error(err)
		assert.Equal(len(envConfigs), 0)
		// restore install config
		b.InstallConfigs = utils.Configurations{
			BinPath: configs.BinPath,
			BinExtn: configs.BinExtn,
			EtcPath: configs.EtcPath,
		}
	})

	t.Run("test list environment", func(t *testing.T) {
		err := b.ListEnvironment()
		assert.Nil(err)
	})

}

func TestBuild(t *testing.T) {
	assert := assert.New(t)
	os.Setenv("CMSIS_PACK_ROOT", filepath.Join(testRoot, testDir, "packs"))
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner:    RunnerMock{},
			InputFile: filepath.Join(testRoot, testDir, "Test.csolution.yml"),
			Options: builder.Options{
				OutDir: filepath.Join(testRoot, testDir, "OutDir"),
				Packs:  true,
			},
			InstallConfigs: utils.Configurations{
				BinPath: configs.BinPath,
				BinExtn: configs.BinExtn,
				EtcPath: configs.EtcPath,
			},
		},
	}

	t.Run("test setup", func(t *testing.T) {
		b.Setup = true
		err := b.Build()
		assert.Error(err)
		b.Setup = false
	})

	t.Run("test setup with skip convert flag", func(t *testing.T) {
		b.Setup = true
		b.Options.SkipConvert = true
		err := b.Build()
		assert.Error(err)
		b.Setup = false
		b.Options.SkipConvert = false
	})

	t.Run("test build csolution without context", func(t *testing.T) {
		err := b.Build()
		assert.Error(err)
	})

	t.Run("test build csolution with context", func(t *testing.T) {
		b.Options.Contexts = []string{"test.Debug+CM0"}
		err := b.Build()
		assert.Error(err)
	})

	t.Run("test build csolution using cbuild2cmake", func(t *testing.T) {
		b.Options.Contexts = []string{}
		b.Options.UseCbuild2CMake = true
		err := b.Build()
		assert.Error(err)
	})

	t.Run("test build csolution with target option", func(t *testing.T) {
		b.Options.Target = "CMakeTarget"
		err := b.Build()
		assert.Error(err)
	})

	t.Run("test build csolution with skip convert flag", func(t *testing.T) {
		b.Options.SkipConvert = true
		err := b.Build()
		assert.Error(err)
	})
}

func TestRebuild(t *testing.T) {
	assert := assert.New(t)
	os.Setenv("CMSIS_PACK_ROOT", filepath.Join(testRoot, testDir, "packs"))
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner:    RunnerMock{},
			InputFile: filepath.Join(testRoot, testDir, "Test.csolution.yml"),
			Options: builder.Options{
				OutDir:  filepath.Join(testRoot, testDir, "OutDir"),
				Packs:   true,
				Rebuild: true,
			},
			InstallConfigs: utils.Configurations{
				BinPath: configs.BinPath,
				BinExtn: configs.BinExtn,
				EtcPath: configs.EtcPath,
			},
		},
	}

	t.Run("test rebuild csolution without context", func(t *testing.T) {
		err := b.Build()
		assert.Error(err)
	})
}

func TestInstallMissingPacks(t *testing.T) {
	assert := assert.New(t)
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner: RunnerMock{},
			InstallConfigs: utils.Configurations{
				BinPath: configs.BinPath,
				BinExtn: configs.BinExtn,
				EtcPath: configs.EtcPath,
			},
			Options: builder.Options{
				Packs: true,
			},
		},
	}

	t.Run("test install missing packs", func(t *testing.T) {
		err := b.InstallMissingPacks()
		assert.Nil(err)
	})

	t.Run("test install missing packs with invalid path", func(t *testing.T) {
		binExtn := b.InstallConfigs.BinExtn
		b.InstallConfigs.BinExtn = "invalid_path"
		err := b.InstallMissingPacks()
		b.InstallConfigs.BinExtn = binExtn
		assert.Error(err)
	})

	t.Run("test install missing packs with no --pack arg", func(t *testing.T) {
		b.Options.Packs = false
		err := b.InstallMissingPacks()
		assert.Nil(err)
	})
}

func TestGetCprjFilePath(t *testing.T) {
	assert := assert.New(t)
	testIdxFile := filepath.Join(testRoot, testDir, "Test.cbuild-idx.yml")
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner: RunnerMock{},
		},
	}

	t.Run("test idx file missing", func(t *testing.T) {
		path, err := b.getCprjFilePath(
			"missingfile.cbuild-idx.yml",
			"HelloWorld_cm0plus.Debug+FRDM-K32L3A6")
		assert.Error(err)
		assert.Equal(path, "")
	})

	t.Run("test get cprj file path with invalid input context", func(t *testing.T) {
		path, err := b.getCprjFilePath(
			testIdxFile,
			"Unknown.Build+Target")
		assert.Error(err)
		assert.Equal(path, "")
	})

	t.Run("test get cprj file path", func(t *testing.T) {
		path, err := b.getCprjFilePath(
			testIdxFile,
			"HelloWorld_cm0plus.Debug+FRDM-K32L3A6")
		assert.Nil(err)
		assert.Equal(path, filepath.Join(testRoot, testDir, "cm0plus", "HelloWorld_cm0plus.Debug+FRDM-K32L3A6.cprj"))
	})
}

func TestGetSelectedContexts(t *testing.T) {
	assert := assert.New(t)
	testSetFile := filepath.Join(testRoot, testDir, "Test.cbuild-set.yml")
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner: RunnerMock{},
		},
	}

	t.Run("test with missing set file", func(t *testing.T) {
		b.Options.UseContextSet = true
		contexts, err := b.getSelectedContexts("missingfile.cbuild-set.yml")
		assert.Error(err)
		assert.Len(contexts, 0)
	})

	t.Run("test get contexts from set file", func(t *testing.T) {
		expectedContexts := []string{
			"test2.Debug+CM0",
			"test2.Debug+CM3",
			"test1.Debug+CM0",
			"test1.Release+CM0",
		}
		b.Options.UseContextSet = true
		contexts, err := b.getSelectedContexts(testSetFile)
		assert.Nil(err)
		assert.Equal(contexts, expectedContexts)
	})

	t.Run("test get contexts from idx file", func(t *testing.T) {
		expectedContexts := []string{
			"HelloWorld_cm0plus.Debug+FRDM-K32L3A6",
			"HelloWorld_cm0plus.Release+FRDM-K32L3A6",
			"HelloWorld_cm4.Debug+FRDM-K32L3A6",
			"HelloWorld_cm4.Release+FRDM-K32L3A6",
		}
		b.Options.UseContextSet = false
		contexts, err := b.getSelectedContexts(filepath.Join(testRoot, testDir, "Test.cbuild-idx.yml"))
		assert.Nil(err)
		assert.Equal(contexts, expectedContexts)
	})
}

func TestGetIdxFilePath(t *testing.T) {
	assert := assert.New(t)
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner: RunnerMock{},
		},
	}

	t.Run("test invalid input file", func(t *testing.T) {
		b.InputFile = filepath.Join(testRoot, testDir, "TestSolution/invalid_file.yml")

		path, err := b.getIdxFilePath()
		assert.Error(err)
		assert.Equal(path, "")
	})

	t.Run("test get idx file path", func(t *testing.T) {
		b.InputFile = filepath.Join(testRoot, testDir, "TestSolution/test.csolution.yml")

		path, err := b.getIdxFilePath()
		assert.Nil(err)
		assert.Equal(path, utils.NormalizePath(filepath.Join(testRoot, testDir, "TestSolution/test.cbuild-idx.yml")))
	})
}

func TestFormulateArg(t *testing.T) {
	assert := assert.New(t)
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner:    RunnerMock{},
			InputFile: filepath.Join(testRoot, testDir, "Test.csolution.yml"),
		},
	}

	t.Run("test default arg", func(t *testing.T) {
		args := b.formulateArgs([]string{"convert"})
		strArg := utils.NormalizePath(strings.Join(args, " "))
		assert.Equal("convert --solution=../../../test/"+testDir+"/Test.csolution.yml --no-check-schema --no-update-rte", strArg)
	})

	t.Run("test context-set arg", func(t *testing.T) {
		b.Options = builder.Options{
			OutDir:        filepath.Join(testRoot, testDir, "OutDir"),
			Contexts:      []string{"test.Debug+Target", "test.Release+Target"},
			UseContextSet: true,
		}
		args := b.formulateArgs([]string{"convert"})
		strArg := utils.NormalizePath(strings.Join(args, " "))
		assert.Equal("convert --solution=../../../test/"+testDir+"/Test.csolution.yml --no-check-schema --no-update-rte --context=test.Debug+Target --context=test.Release+Target --context-set", strArg)
	})

	t.Run("test --active arg", func(t *testing.T) {
		b.Options = builder.Options{
			TargetSet:    "test",
			UseTargetSet: true,
		}
		args := b.formulateArgs([]string{"convert"})
		strArg := utils.NormalizePath(strings.Join(args, " "))
		assert.Equal("convert --solution=../../../test/"+testDir+"/Test.csolution.yml --no-check-schema --no-update-rte --active=test", strArg)
	})

	t.Run("test --active <empty arg>", func(t *testing.T) {
		b.Options = builder.Options{
			TargetSet:    "",
			UseTargetSet: true,
		}
		args := b.formulateArgs([]string{"convert"})
		strArg := utils.NormalizePath(strings.Join(args, " "))
		assert.Equal("convert --solution=../../../test/"+testDir+"/Test.csolution.yml --no-check-schema --no-update-rte --active=", strArg)
	})
}

func TestGetCbuildSetFilePath(t *testing.T) {
	assert := assert.New(t)

	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner: RunnerMock{},
		},
	}

	t.Run("test get cbuild-set file path", func(t *testing.T) {
		b.InputFile = filepath.Join(testRoot, testDir, "TestSolution/test.csolution.yml")

		path := b.getCbuildSetFilePath()
		assert.Equal(path, utils.NormalizePath(filepath.Join(testRoot, testDir, "TestSolution/test.cbuild-set.yml")))
	})

	t.Run("test get cbuild-set file path with output option", func(t *testing.T) {
		b.InputFile = filepath.Join(testRoot, testDir, "TestSolution/test.csolution.yml")
		b.Options.Output = "OutOfTree"
		path := b.getCbuildSetFilePath()
		assert.Equal(path, utils.NormalizePath("OutOfTree/test.cbuild-set.yml"))
	})
}

func TestHasRebuildNode(t *testing.T) {
	assert := assert.New(t)

	b := CSolutionBuilder{}

	t.Run("test file not found", func(t *testing.T) {
		rebuild, err := b.hasRebuildNode("non_existing_file")
		assert.Error(err)
		assert.False(rebuild)
	})

	t.Run("test no contexts to rebuild", func(t *testing.T) {
		testIdxFile := filepath.Join(testRoot, testDir, "Test.cbuild-idx.yml")

		rebuild, err := b.hasRebuildNode(testIdxFile)
		assert.Nil(err)
		assert.False(rebuild)
	})

	t.Run("test contexts to rebuild found", func(t *testing.T) {
		testIdxFile := filepath.Join(testRoot, testDir, "Rebuild.cbuild-idx.yml")

		rebuild, err := b.hasRebuildNode(testIdxFile)
		assert.Nil(err)
		assert.True(rebuild)
	})
}

func TestIsProjectMoved(t *testing.T) {
	assert := assert.New(t)
	tmpDir := filepath.Join(testRoot, testDir, "tmp")
	_ = os.RemoveAll(tmpDir)

	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner:    RunnerMock{},
			InputFile: filepath.Join(testRoot, testDir, "Test.csolution.yml"),
		},
	}

	writeTestCMakeCache := func(tmpDirPath, content string) {
		_ = os.RemoveAll(tmpDirPath)
		_ = os.MkdirAll(tmpDirPath, os.ModePerm)
		cmakeCacheFile := filepath.Join(tmpDirPath, "CMakeCache.txt")
		_ = os.WriteFile(cmakeCacheFile, []byte(content), 0600)
	}

	t.Run("test cache file not found", func(t *testing.T) {
		assert.False(b.isProjectMoved())
	})

	t.Run("test project not moved", func(t *testing.T) {
		content := "CMAKE_CACHEFILE_DIR:INTERNAL=" + tmpDir
		writeTestCMakeCache(tmpDir, content)
		defer os.RemoveAll(tmpDir)

		assert.False(b.isProjectMoved())
	})

	t.Run("test project moved", func(t *testing.T) {
		content := "CMAKE_CACHEFILE_DIR:INTERNAL=/home/test/tmp"
		writeTestCMakeCache(tmpDir, content)
		defer os.RemoveAll(tmpDir)

		assert.True(b.isProjectMoved())
	})
}

func TestNeedRebuild(t *testing.T) {
	assert := assert.New(t)
	tmpDir := filepath.Join(testRoot, testDir, "tmp")
	_ = os.RemoveAll(tmpDir)

	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner:    RunnerMock{},
			InputFile: filepath.Join(testRoot, testDir, "Test.csolution.yml"),
		},
	}

	t.Run("rebuild needed when user specifies -r", func(t *testing.T) {
		b.Options.Rebuild = true
		rebuild, err := b.needRebuild()
		assert.Nil(err)
		assert.False(rebuild)
	})

	t.Run("check rebuild only when --cbuild2cmake", func(t *testing.T) {
		b.Options.Rebuild = false
		b.Options.UseCbuild2CMake = false
		rebuild, err := b.needRebuild()
		assert.Nil(err)
		assert.False(rebuild)
	})

	t.Run("check rebuild needed on new project", func(t *testing.T) {
		b.Options.Rebuild = false
		b.Options.UseCbuild2CMake = true
		rebuild, err := b.needRebuild()
		assert.Nil(err)
		assert.False(rebuild)
	})

	t.Run("check rebuild needed when project moved", func(t *testing.T) {
		b.Options.Rebuild = false
		b.Options.UseCbuild2CMake = true
		content := "CMAKE_CACHEFILE_DIR:INTERNAL=/home/test/tmp"
		_ = os.RemoveAll(tmpDir)
		_ = os.MkdirAll(tmpDir, os.ModePerm)
		cmakeCacheFile := filepath.Join(tmpDir, "CMakeCache.txt")
		_ = os.WriteFile(cmakeCacheFile, []byte(content), 0600)

		rebuild, err := b.needRebuild()
		assert.Nil(err)
		assert.True(rebuild)

		_ = os.RemoveAll(tmpDir)
	})

	t.Run("check rebuild needed when project not moved with no rebuild nodes in idx", func(t *testing.T) {
		b.Options.Rebuild = false
		b.Options.UseCbuild2CMake = true
		content := "CMAKE_CACHEFILE_DIR:INTERNAL=" + tmpDir
		_ = os.RemoveAll(tmpDir)
		_ = os.MkdirAll(tmpDir, os.ModePerm)
		cmakeCacheFile := filepath.Join(tmpDir, "CMakeCache.txt")
		_ = os.WriteFile(cmakeCacheFile, []byte(content), 0600)

		rebuild, err := b.needRebuild()
		assert.Nil(err)
		assert.False(rebuild)

		_ = os.RemoveAll(tmpDir)
	})

	t.Run("check rebuild needed when solution tmp directory is present but context tmp is absent", func(t *testing.T) {
		b.Options.Rebuild = false
		b.Options.UseCbuild2CMake = true
		tmpDir := filepath.Join(testRoot, testDir, "custom/tmp/path")
		content := "CMAKE_CACHEFILE_DIR:INTERNAL=" + tmpDir
		_ = os.RemoveAll(tmpDir)
		_ = os.MkdirAll(tmpDir, os.ModePerm)
		cmakeCacheFile := filepath.Join(tmpDir, "CMakeCache.txt")
		_ = os.WriteFile(cmakeCacheFile, []byte(content), 0600)

		rebuild, err := b.needRebuild()
		assert.Nil(err)
		assert.True(rebuild)

		_ = os.RemoveAll(tmpDir)
	})
}

func TestGetContextsToClean(t *testing.T) {
	assert := assert.New(t)
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner:    RunnerMock{},
			InputFile: filepath.Join(testRoot, testDir, "TestSolution/test.csolution.yml"),
			InstallConfigs: utils.Configurations{
				BinPath: configs.BinPath,
				BinExtn: configs.BinExtn,
				EtcPath: configs.EtcPath,
			},
		},
	}

	t.Run("test get contexts to clean from -c", func(t *testing.T) {
		b.Options.Contexts = []string{"test.Release+CM0"}

		contexts, err := b.getContextsToClean()
		assert.Nil(err)
		assert.Equal(1, len(contexts))
		assert.Equal("test.Release+CM0", contexts[0])
	})

	t.Run("test get contexts to clean from -a", func(t *testing.T) {
		b.InputFile = filepath.Join(testRoot, testDir, "TestSolution/test.csolution.yml")
		b.Options.Contexts = []string{}
		b.Options.TargetSet = "CM0@Custom3"

		contexts, err := b.getContextsToClean()
		assert.Nil(err)
		assert.Equal(1, len(contexts))
		assert.Equal("test.Debug+CM0", contexts[0])
	})

	t.Run("test get contexts to clean with invalid options -c and -a", func(t *testing.T) {
		b.Options.Contexts = []string{"test.Release+CM0"}
		b.Options.TargetSet = "CM0"

		contexts, err := b.getContextsToClean()
		assert.Error(err)
		assert.Equal(0, len(contexts))
	})

	t.Run("test get contexts to clean with invalid options -a and -S", func(t *testing.T) {
		b.Options.Contexts = []string{""}
		b.Options.TargetSet = "CM3"
		b.Options.UseContextSet = true

		contexts, err := b.getContextsToClean()
		assert.Error(err)
		assert.Equal(0, len(contexts))
	})
}

func TestIsCompilerRootChanged(t *testing.T) {
	assert := assert.New(t)

	baseDir := utils.NormalizePath(filepath.Join(testRoot, testDir, "TestSolution"))
	baseDir, _ = filepath.Abs(baseDir)
	inputFile := filepath.Join(baseDir, "test.csolution.yml")
	outputDir := ""

	// Helper to create roots.cmake
	writeRoots := func(content string) string {
		rootsPath := filepath.Join(baseDir, "tmpdir/roots.cmake")
		dir := filepath.Dir(rootsPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("failed to create directory for roots.cmake: %v", err)
		}
		_ = os.WriteFile(rootsPath, []byte(content), 0600)
		return rootsPath
	}

	// Helper to create a dummy tmp dir and roots.cmake
	getBuilder := func(etcPath string) CSolutionBuilder {
		return CSolutionBuilder{
			BuilderParams: builder.BuilderParams{
				Runner:    RunnerMock{},
				InputFile: inputFile,
				Options: builder.Options{
					Output: outputDir,
				},
				InstallConfigs: utils.Configurations{
					EtcPath: etcPath,
				},
			},
		}
	}

	// Case 1: roots.cmake exists, CMSIS_COMPILER_ROOT matches etcPath
	t.Run("roots.cmake matches", func(t *testing.T) {
		content := `set(CMSIS_COMPILER_ROOT \"` + baseDir + `\" CACHE PATH \"CMSIS compiler root\")`
		writeRoots(content)
		b := getBuilder(baseDir)
		assert.False(b.isCompilerRootChanged(), "expected false, got true")
	})

	// Case 2: roots.cmake exists, CMSIS_COMPILER_ROOT differs from etcPath
	t.Run("roots.cmake differs", func(t *testing.T) {
		content := `set(CMSIS_COMPILER_ROOT \"/some/other/path\" CACHE PATH \"CMSIS compiler root\")`
		writeRoots(content)
		b := getBuilder(baseDir)
		assert.True(b.isCompilerRootChanged(), "expected true, got false")
	})

	// Case 3: roots.cmake missing
	t.Run("roots.cmake missing", func(t *testing.T) {
		os.RemoveAll(filepath.Join(baseDir, "tmpdir"))
		b := getBuilder(baseDir)
		assert.False(b.isCompilerRootChanged(), "expected false, got true")
	})

	// Case 4: roots.cmake exists, but CMSIS_COMPILER_ROOT missing
	t.Run("CMSIS_COMPILER_ROOT missing", func(t *testing.T) {
		content := `set(SOME_OTHER_VAR \"/foo/bar\")`
		writeRoots(content)
		b := getBuilder(baseDir)
		assert.False(b.isCompilerRootChanged(), "expected false, got true")
	})

	// Case 5: roots.cmake exists, but CMSIS_COMPILER_ROOT malformed
	t.Run("CMSIS_COMPILER_ROOT malformed", func(t *testing.T) {
		content := `set(CMSIS_COMPILER_ROOT /no/quotes)`
		writeRoots(content)
		b := getBuilder(baseDir)
		assert.False(b.isCompilerRootChanged(), "expected false, got true")
	})

}

func TestCleanTmpOut(t *testing.T) {
	assert := assert.New(t)
	b := CSolutionBuilder{
		BuilderParams: builder.BuilderParams{
			Runner:    RunnerMock{},
			InputFile: filepath.Join(testRoot, testDir, "TestSolution/test.csolution.yml"),
			InstallConfigs: utils.Configurations{
				BinPath: configs.BinPath,
				BinExtn: configs.BinExtn,
				EtcPath: configs.EtcPath,
			},
		},
	}
	t.Run("test clean when 'out' directory is inside 'tmp' directory", func(t *testing.T) {
		b.Options.UseCbuild2CMake = true
		b.Options.Contexts = []string{"test.Debug+CM0"}
		tmpDir := filepath.Join(testRoot, testDir, "TestSolution/tmpdir")
		outDir := filepath.Join(tmpDir, "test")
		_ = os.MkdirAll(outDir, os.ModePerm)
		cbuildFile := filepath.Join(outDir, "test.Debug+CM0.cbuild.yml")
		_ = os.WriteFile(cbuildFile, []byte("dummy"), 0600)
		spuriousFile := filepath.Join(tmpDir, "spurious.txt")
		_ = os.WriteFile(spuriousFile, []byte("dummy"), 0600)

		err := b.Clean()
		assert.Nil(err)
		assert.FileExists(cbuildFile)
		assert.NoFileExists(spuriousFile)

		_ = os.RemoveAll(tmpDir)
	})
}

func TestCleanPresetBuilds(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "native source")
	require.NoError(t, os.Mkdir(source, 0700))
	cmake := filepath.Join(dir, "cmake"+configs.BinExtn)
	require.NoError(t, os.WriteFile(cmake, nil, 0600))
	require.NoError(t, os.Chmod(cmake, 0700))
	t.Setenv("PATH", dir)

	idxFile := filepath.Join(dir, "sample.cbuild-idx.yml")
	require.NoError(t, os.WriteFile(idxFile, []byte(`build-idx:
  rebuild: true
  cbuilds:
    - cbuild: sample.cbuild.yml
      cmake: true
      project: sample
      configuration: .Debug+Target
`), 0600))
	cbuildFile := filepath.Join(dir, "sample.cbuild.yml")
	cbuild := `build:
  cmake:
    source: native source
    preset:
      configure: configure-debug
      build: build-debug
      binary-dir: native source
`
	require.NoError(t, os.WriteFile(cbuildFile, []byte(cbuild), 0600))

	runner := &RunnerMockWithArgCapture{}
	b := CSolutionBuilder{BuilderParams: builder.BuilderParams{Runner: runner}}
	contexts := []string{"sample.Debug+Target"}
	require.NoError(t, b.cleanPresetBuilds(idxFile, contexts))
	assert.Empty(t, runner.capturedArgs)

	cache := filepath.Join(source, "CMakeCache.txt")
	require.NoError(t, os.WriteFile(cache, nil, 0600))
	require.NoError(t, b.cleanPresetBuilds(idxFile, []string{"sample.Release+Target"}))
	assert.Empty(t, runner.capturedArgs)

	require.NoError(t, b.cleanPresetBuilds(idxFile, contexts))
	cleanArgs := []string{"-E", "chdir", source, cmake, "--build", "--preset", "build-debug", "--target", "clean"}
	assert.Equal(t, cleanArgs, runner.capturedArgs)
	assert.FileExists(t, cache)

	b.InputFile = filepath.Join(dir, "sample.csolution.yml")
	require.NoError(t, os.WriteFile(b.InputFile, []byte("solution: {}\n"), 0600))
	b.InstallConfigs = utils.Configurations{BinPath: configs.BinPath, BinExtn: configs.BinExtn, EtcPath: configs.EtcPath}
	b.Options = builder.Options{UseCbuild2CMake: true, SkipConvert: true, NoDatabase: true}
	runner.output = contexts[0]

	t.Run("automatic rebuild cleans preset tree", func(t *testing.T) {
		runner.capturedArgs = nil
		require.NoError(t, b.Build())
		assert.Equal(t, cleanArgs, runner.capturedArgs)
	})

	t.Run("automatic rebuild removes a preset cache in the output directory", func(t *testing.T) {
		outDir := filepath.Join(dir, "out")
		require.NoError(t, os.Mkdir(outDir, 0700))
		outCache := filepath.Join(outDir, "CMakeCache.txt")
		require.NoError(t, os.WriteFile(outCache, nil, 0600))
		outCbuild := strings.Replace(cbuild, "binary-dir: native source", "binary-dir: out", 1)
		require.NoError(t, os.WriteFile(cbuildFile, []byte(outCbuild), 0600))

		require.NoError(t, b.Build())
		assert.NotContains(t, runner.capturedArgs, "clean")
		assert.NoFileExists(t, outCache)
	})

	t.Run("invalid preset build directory", func(t *testing.T) {
		invalidCbuild := strings.Replace(cbuild, "binary-dir: native source", `binary-dir: "native\x00source"`, 1)
		require.NoError(t, os.WriteFile(cbuildFile, []byte(invalidCbuild), 0600))
		require.ErrorContains(t, b.Clean(), `check CMake build tree for "sample.Debug+Target"`)
	})

	require.NoError(t, os.WriteFile(cbuildFile, []byte(cbuild), 0600))
	t.Run("CMake unavailable", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		err := b.Clean()
		require.ErrorContains(t, err, `find CMake to clean "sample.Debug+Target"`)
		require.ErrorIs(t, err, exec.ErrNotFound)
	})

	t.Run("clean command failed", func(t *testing.T) {
		cleanErr := errors.New("clean failed")
		runner := &RunnerMockWithArgCapture{err: cleanErr}
		failingBuilder := b
		failingBuilder.Runner = runner
		err := failingBuilder.cleanPresetBuilds(idxFile, contexts)
		require.ErrorContains(t, err, `clean CMake preset "build-debug" for "sample.Debug+Target"`)
		require.ErrorIs(t, err, cleanErr)
		assert.Equal(t, cleanArgs, runner.capturedArgs)
	})
}

func TestCleanPresetBuildsMetadata(t *testing.T) {
	contexts := []string{"sample.Debug+Target"}
	b := CSolutionBuilder{}
	t.Run("missing index", func(t *testing.T) {
		idxFile := filepath.Join(t.TempDir(), "sample.cbuild-idx.yml")
		require.ErrorIs(t, b.cleanPresetBuilds(idxFile, contexts), os.ErrNotExist)
	})

	const index = `build-idx:
  cbuilds:
    - cbuild: sample.cbuild.yml
      cmake: true
      project: sample
      configuration: .Debug+Target
`

	for _, tc := range []struct {
		name     string
		metadata string
		wantErr  string
	}{
		{name: "missing build metadata"},
		{name: "no preset", metadata: "build: {cmake: {source: native}}\n"},
		{
			name:     "malformed build metadata",
			metadata: "build: [",
			wantErr:  `read build metadata for "sample.Debug+Target"`,
		},
		{
			name:     "incomplete preset",
			metadata: "build: {cmake: {source: native, preset: {build: build-debug}}}\n",
			wantErr:  `incomplete CMake preset metadata for "sample.Debug+Target"`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			idxFile := filepath.Join(dir, "sample.cbuild-idx.yml")
			require.NoError(t, os.WriteFile(idxFile, []byte(index), 0600))
			if tc.metadata != "" {
				cbuildFile := filepath.Join(dir, "sample.cbuild.yml")
				require.NoError(t, os.WriteFile(cbuildFile, []byte(tc.metadata), 0600))
			}

			err := b.cleanPresetBuilds(idxFile, contexts)
			if tc.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.wantErr)
			}
		})
	}
}

func TestRunCSolutionQuietMode(t *testing.T) {
	assert := assert.New(t)

	t.Run("Quiet mode removes verbose flag", func(t *testing.T) {
		runnerCapture := &RunnerMockWithArgCapture{}
		b := CSolutionBuilder{
			BuilderParams: builder.BuilderParams{
				Runner:    runnerCapture,
				InputFile: filepath.Join(testRoot, testDir, "TestSolution/test.csolution.yml"),
				InstallConfigs: utils.Configurations{
					BinPath: configs.BinPath,
					BinExtn: configs.BinExtn,
					EtcPath: configs.EtcPath,
				},
			},
		}

		// Call runCSolution with quiet=true and --verbose in args
		args := []string{"convert", "--verbose", "some-file.yml"}
		output, err := b.runCSolution(args, true)
		assert.Equal("", output)
		assert.Nil(err)

		// Verify --verbose was removed from captured args
		assert.NotContains(runnerCapture.capturedArgs, "--verbose")
		assert.Contains(runnerCapture.capturedArgs, "convert")
		assert.Contains(runnerCapture.capturedArgs, "some-file.yml")
	})
}
