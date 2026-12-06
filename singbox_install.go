package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"time"
)

const singBoxVersion = "1.14.7"

func ensureSingBoxInstalled() (string, error) {
	if bin := os.Getenv("RXUI_SING_BOX_BIN"); bin != "" {
		return filepath.Abs(bin)
	}
	archiveArch, binaryName := runtime.GOARCH, "sing-box"
	if runtime.GOOS == "linux" {
		muslArch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
		if muslArch != "" {
			if _, err := os.Stat("/lib/ld-musl-" + muslArch + ".so.1"); err == nil {
				archiveArch += "-musl"
				binaryName += "-musl"
			}
		}
	}
	bin, err := filepath.Abs(filepath.Join("bin", binaryName))
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(bin); err == nil && info.Mode().IsRegular() {
		return bin, nil
	}
	checksums := map[string]string{
		"amd64":      "f75e976ec0159c7d4734708d66247303a3f5c923614aa37c5764bfd82e57b97a",
		"arm64":      "281d1ac13395622b14c79db146403fdae6d16b1eb7ac421dfbc29e55a6e0d54a",
		"amd64-musl": "eeefe94753321ecf679d5f12e5e7c287889304be50a7185b975a55a6e900fc39",
		"arm64-musl": "bac1ea2997b5483704d851bc734a88bad97843c026f3458b6440b064ecc2594f",
	}
	checksum := checksums[archiveArch]
	if runtime.GOOS != "linux" || checksum == "" {
		return "", fmt.Errorf("该平台请通过 RXUI_SING_BOX_BIN 指定已安装的 sing-box")
	}
	if err := os.MkdirAll(filepath.Dir(bin), 0755); err != nil {
		return "", err
	}
	archive, err := os.CreateTemp(filepath.Dir(bin), ".sing-box-*.tar.gz")
	if err != nil {
		return "", err
	}
	defer os.Remove(archive.Name())
	defer archive.Close()
	url := fmt.Sprintf("https://github.com/SagerNet/sing-box/releases/download/v%s/sing-box-%s-linux-%s.tar.gz", singBoxVersion, singBoxVersion, archiveArch)
	client := http.Client{Timeout: 90 * time.Second}
	res, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载 sing-box 失败: HTTP %d", res.StatusCode)
	}
	hash := sha256.New()
	const maxArchiveSize = 64 << 20
	n, err := io.Copy(io.MultiWriter(archive, hash), io.LimitReader(res.Body, maxArchiveSize+1))
	if err != nil {
		return "", err
	}
	if n > maxArchiveSize || hex.EncodeToString(hash.Sum(nil)) != checksum {
		return "", fmt.Errorf("sing-box 发布包 SHA-256 校验失败")
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return bin, extractSingBox(archive, bin)
}

func extractSingBox(archive io.Reader, bin string) error {
	z, err := gzip.NewReader(archive)
	if err != nil {
		return err
	}
	defer z.Close()
	t := tar.NewReader(z)
	for {
		h, err := t.Next()
		if err == io.EOF {
			return fmt.Errorf("发布包中缺少 sing-box 二进制")
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || path.Base(h.Name) != "sing-box" {
			continue
		}
		tmp, err := os.CreateTemp(filepath.Dir(bin), ".sing-box-bin-*")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())
		_, copyErr := io.Copy(tmp, t)
		closeErr := tmp.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		if err := os.Chmod(tmp.Name(), 0755); err != nil {
			return err
		}
		return os.Rename(tmp.Name(), bin)
	}
}
