// QCA 并发隔离验证工单测试
// 唯一标识: qca-concurrent-20261205-C-filemove
// workitemId: 69955
// dispatchId: 27149
// 本文件只新增针对 util.CopyFileAndRemoveSource 的真实文件系统边界回归测试，
// 不修改生产实现，所有用例均使用 t.TempDir() 隔离。
package util

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func qcaConcurrentFileMoveWriteFile(t *testing.T, path string, content []byte) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, content, 0o600))
}

func qcaConcurrentFileMoveReadFile(t *testing.T, path string) []byte {
	t.Helper()
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	return content
}

func qcaConcurrentFileMoveRequireMissing(t *testing.T, path string) {
	t.Helper()
	_, err := os.Stat(path)
	require.True(t, os.IsNotExist(err), "expected %q to not exist, stat error: %v", path, err)
}

// TestQCAConcurrentFileMoveBinaryContent 验证包含 0x00/0xff 的二进制内容逐字节复制且源文件消失。
func TestQCAConcurrentFileMoveBinaryContent(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.bin")
	dest := filepath.Join(dir, "dest.bin")

	content := make([]byte, 512)
	for i := range content {
		content[i] = byte(i % 256)
	}
	require.Equal(t, byte(0x00), content[0])
	require.Equal(t, byte(0xff), content[255])
	qcaConcurrentFileMoveWriteFile(t, source, content)

	require.NoError(t, CopyFileAndRemoveSource(source, dest))

	got := qcaConcurrentFileMoveReadFile(t, dest)
	require.True(t, bytes.Equal(content, got), "destination content must match source byte-for-byte")
	info, err := os.Stat(dest)
	require.NoError(t, err)
	require.Equal(t, int64(len(content)), info.Size())
	qcaConcurrentFileMoveRequireMissing(t, source)
}

// TestQCAConcurrentFileMoveEmptyFile 验证空文件可以正常移动。
func TestQCAConcurrentFileMoveEmptyFile(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "empty.txt")
	dest := filepath.Join(dir, "moved.txt")

	qcaConcurrentFileMoveWriteFile(t, source, []byte{})

	require.NoError(t, CopyFileAndRemoveSource(source, dest))

	info, err := os.Stat(dest)
	require.NoError(t, err)
	require.Equal(t, int64(0), info.Size())
	require.Empty(t, qcaConcurrentFileMoveReadFile(t, dest))
	qcaConcurrentFileMoveRequireMissing(t, source)
}

// TestQCAConcurrentFileMoveOverwriteLongerDestination 验证覆盖更长的已有目的文件后被正确截断。
func TestQCAConcurrentFileMoveOverwriteLongerDestination(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.txt")
	dest := filepath.Join(dir, "dest.txt")

	newContent := []byte("short")
	staleContent := bytes.Repeat([]byte{0xAA}, 4096)
	qcaConcurrentFileMoveWriteFile(t, source, newContent)
	qcaConcurrentFileMoveWriteFile(t, dest, staleContent)

	require.NoError(t, CopyFileAndRemoveSource(source, dest))

	got := qcaConcurrentFileMoveReadFile(t, dest)
	require.Equal(t, newContent, got, "destination must be truncated to the source length with no stale tail")
	info, err := os.Stat(dest)
	require.NoError(t, err)
	require.Equal(t, int64(len(newContent)), info.Size())
	qcaConcurrentFileMoveRequireMissing(t, source)
}

// TestQCAConcurrentFileMoveSpaceAndUnicodePaths 验证带空格与 Unicode 的路径可以成功移动。
func TestQCAConcurrentFileMoveSpaceAndUnicodePaths(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source file 源 文件.txt")
	destDir := filepath.Join(dir, "目标 目录")
	dest := filepath.Join(destDir, "dest 文件.txt")
	content := []byte("space and unicode path content")

	qcaConcurrentFileMoveWriteFile(t, source, content)
	require.NoError(t, os.MkdirAll(destDir, 0o700))

	require.NoError(t, CopyFileAndRemoveSource(source, dest))

	require.Equal(t, content, qcaConcurrentFileMoveReadFile(t, dest))
	qcaConcurrentFileMoveRequireMissing(t, source)
}

// TestQCAConcurrentFileMoveMissingSourceKeepsDestination 验证源不存在时失败且已有目的文件保持原字节。
func TestQCAConcurrentFileMoveMissingSourceKeepsDestination(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "does-not-exist.txt")
	dest := filepath.Join(dir, "existing.txt")
	existing := []byte("pre-existing destination bytes")

	qcaConcurrentFileMoveWriteFile(t, dest, existing)

	err := CopyFileAndRemoveSource(source, dest)

	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to open source file")
	require.Equal(t, existing, qcaConcurrentFileMoveReadFile(t, dest), "pre-existing destination must keep its original bytes")
}

// TestQCAConcurrentFileMoveMissingDestinationParent 验证目的父目录不存在时失败且源原字节保留。
func TestQCAConcurrentFileMoveMissingDestinationParent(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.txt")
	dest := filepath.Join(dir, "missing-parent", "dest.txt")
	content := []byte("source bytes must survive a failed move")

	qcaConcurrentFileMoveWriteFile(t, source, content)

	err := CopyFileAndRemoveSource(source, dest)

	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to create destination file")
	require.Equal(t, content, qcaConcurrentFileMoveReadFile(t, source))
	qcaConcurrentFileMoveRequireMissing(t, dest)
}

// TestQCAConcurrentFileMoveDestinationIsDirectory 验证目的路径为目录时失败且源原字节保留。
func TestQCAConcurrentFileMoveDestinationIsDirectory(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.txt")
	dest := filepath.Join(dir, "dest-dir")
	content := []byte("source bytes must survive a directory destination")

	qcaConcurrentFileMoveWriteFile(t, source, content)
	require.NoError(t, os.MkdirAll(dest, 0o700))

	err := CopyFileAndRemoveSource(source, dest)

	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to create destination file")
	require.Equal(t, content, qcaConcurrentFileMoveReadFile(t, source))
	info, statErr := os.Stat(dest)
	require.NoError(t, statErr)
	require.True(t, info.IsDir())
}

// TestQCAConcurrentFileMoveSourceIsDirectoryCleansDestination 验证源为目录导致 io.Copy 读失败后
// 本次创建的目的文件被清理，源目录及其内容保留。
func TestQCAConcurrentFileMoveSourceIsDirectoryCleansDestination(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("reading a directory may block on Windows; directory read failure is asserted on Unix only")
	}

	dir := t.TempDir()
	sourceDir := filepath.Join(dir, "source-dir")
	innerFile := filepath.Join(sourceDir, "inner.txt")
	innerContent := []byte("inner file must stay untouched")
	dest := filepath.Join(dir, "dest.txt")

	require.NoError(t, os.MkdirAll(sourceDir, 0o700))
	qcaConcurrentFileMoveWriteFile(t, innerFile, innerContent)

	err := CopyFileAndRemoveSource(sourceDir, dest)

	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to copy file from")
	qcaConcurrentFileMoveRequireMissing(t, dest)
	info, statErr := os.Stat(sourceDir)
	require.NoError(t, statErr)
	require.True(t, info.IsDir())
	require.Equal(t, innerContent, qcaConcurrentFileMoveReadFile(t, innerFile))
}
