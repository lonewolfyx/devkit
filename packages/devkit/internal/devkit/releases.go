package devkit

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
)

type releaseResolver func(context.Context, downloadSource) (artifact, error)

type artifact struct {
	Link, ChecksumLink string
	Size               int64
	SHA256             string
}

var errNoRelease = errors.New("官网未提供适用于此 Mac 的安装包，请查看软件官网")

func (s downloadSource) latest(ctx context.Context) (artifact, error) {
	a := artifact{Link: s.url}
	if s.resolve != nil {
		var err error
		a, err = s.resolve(ctx, s)
		if err != nil {
			return artifact{}, err
		}
	}
	if !s.permits(a.Link) || a.Size < 0 || a.Size > maxPackageSize {
		return artifact{}, errors.New("未通过官方安装包地址或大小检查")
	}
	if (s.format == "binary" || s.format == "tar.gz") && a.SHA256 == "" {
		return artifact{}, errors.New("缺少命令行安装程序的官方 SHA-256 校验值")
	}
	if a.SHA256 != "" {
		if raw, err := hex.DecodeString(a.SHA256); err != nil || len(raw) != 32 {
			return artifact{}, errors.New("无效的官方 SHA-256 校验值")
		}
		a.SHA256 = strings.ToLower(a.SHA256)
	}
	return a, nil
}

func (s downloadSource) readJSON(ctx context.Context, link string, dst any) error {
	b, err := s.metadata(ctx, link)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, dst); err != nil {
		return errors.New("无法读取官方版本信息，请查看软件官网")
	}
	return nil
}

// Only extract the vendor's specific package path, never an arbitrary link.
func pageLink(pattern string) releaseResolver {
	return func(ctx context.Context, s downloadSource) (artifact, error) {
		b, err := s.metadata(ctx, s.url)
		if err != nil {
			return artifact{}, err
		}
		re := regexp.MustCompile(s.expand(pattern))
		link := re.FindString(strings.ReplaceAll(string(b), `\/`, "/"))
		if link == "" {
			return artifact{}, errNoRelease
		}
		if strings.HasPrefix(link, "/") {
			base, _ := url.Parse(s.url)
			link = base.Scheme + "://" + base.Host + link
		}
		return artifact{Link: link}, nil
	}
}

func jetBrainsRelease(ctx context.Context, s downloadSource) (artifact, error) {
	var releases map[string][]struct{ Downloads map[string]artifact }
	if err := s.readJSON(ctx, s.url, &releases); err != nil {
		return artifact{}, err
	}
	endpoint, _ := url.Parse(s.url)
	list := releases[endpoint.Query().Get("code")]
	if len(list) == 0 {
		return artifact{}, errNoRelease
	}
	files := list[0].Downloads
	a := files["mac"]
	if s.arch == "arm64" {
		// dotMemory and dotTrace use macARM64 instead of macM1.
		var ok bool
		if a, ok = files["macM1"]; !ok {
			a = files["macARM64"]
		}
	}
	if !strings.HasSuffix(a.Link, ".dmg") || a.Size < 1 || a.ChecksumLink != a.Link+".sha256" {
		return artifact{}, errNoRelease
	}
	return s.withChecksum(ctx, a)
}

// JetBrains, KDE and Node.js publish sha256sum files next to their releases.
func (s downloadSource) withChecksum(ctx context.Context, a artifact) (artifact, error) {
	b, err := s.metadata(ctx, a.ChecksumLink)
	if err != nil {
		return artifact{}, err
	}
	for line := range strings.Lines(string(b)) {
		parts := strings.Fields(line)
		if len(parts) == 2 && strings.TrimPrefix(parts[1], "*") == path.Base(a.Link) {
			a.SHA256 = parts[0]
			return a, nil
		}
	}
	return artifact{}, errors.New("未找到此安装包的官方 SHA-256 校验值")
}

func githubAsset(prefix, pattern string) releaseResolver {
	return func(ctx context.Context, s downloadSource) (artifact, error) {
		var release struct {
			Assets []struct {
				Name, Digest string
				Size         int64
				Link         string `json:"browser_download_url"`
			}
		}
		if err := s.readJSON(ctx, s.url, &release); err != nil {
			return artifact{}, err
		}
		filename := regexp.MustCompile("^" + s.expand(pattern) + "$")
		for _, a := range release.Assets {
			if !filename.MatchString(a.Name) {
				continue
			}
			hash, ok := strings.CutPrefix(a.Digest, "sha256:")
			if !ok || hash == "" || a.Size < 1 || !strings.HasPrefix(a.Link, prefix) || path.Base(a.Link) != a.Name {
				return artifact{}, errors.New("无法确认 GitHub 官方发布包及校验值")
			}
			return artifact{Link: a.Link, Size: a.Size, SHA256: hash}, nil
		}
		return artifact{}, errNoRelease
	}
}

func updateRelease(ctx context.Context, s downloadSource) (artifact, error) {
	var v struct{ URL, SHA256Hash string }
	if err := s.readJSON(ctx, s.url, &v); err != nil {
		return artifact{}, err
	}
	if !strings.HasSuffix(v.URL, "."+s.format) || v.SHA256Hash == "" {
		return artifact{}, errNoRelease
	}
	return artifact{Link: v.URL, SHA256: v.SHA256Hash}, nil
}

func hbuilderRelease(ctx context.Context, s downloadSource) (artifact, error) {
	var v struct{ Files []struct{ Code, Path string } }
	if err := s.readJSON(ctx, s.url, &v); err != nil {
		return artifact{}, err
	}
	code := "mac_simple"
	if s.arch == "arm64" {
		code += "_arm64"
	}
	for _, f := range v.Files {
		if f.Code == code && strings.HasSuffix(f.Path, ".dmg") {
			return artifact{Link: f.Path}, nil
		}
	}
	return artifact{}, errNoRelease
}

func chatGPTRelease(ctx context.Context, s downloadSource) (artifact, error) {
	b, err := s.metadata(ctx, s.url)
	if err != nil {
		return artifact{}, err
	}
	var feed struct {
		Packages []struct {
			Link string `xml:"url,attr"`
			Size int64  `xml:"length,attr"`
		} `xml:"channel>item>enclosure"`
	}
	if err = xml.Unmarshal(b, &feed); err != nil {
		return artifact{}, errNoRelease
	}
	for _, p := range feed.Packages {
		if strings.HasPrefix(path.Base(p.Link), "ChatGPT-darwin-"+s.arch+"-") && strings.HasSuffix(p.Link, ".zip") && p.Size > 0 {
			return artifact{Link: p.Link, Size: p.Size}, nil
		}
	}
	return artifact{}, errNoRelease
}

func electronRelease(ctx context.Context, s downloadSource) (artifact, error) {
	var feed struct {
		CurrentRelease string
		Releases       []struct {
			Version  string
			UpdateTo struct{ URL string }
		}
	}
	if err := s.readJSON(ctx, s.url, &feed); err != nil {
		return artifact{}, err
	}
	for _, r := range feed.Releases {
		if r.Version != "" && r.Version == feed.CurrentRelease && strings.HasSuffix(r.UpdateTo.URL, "."+s.format) {
			return artifact{Link: r.UpdateTo.URL}, nil
		}
	}
	return artifact{}, errNoRelease
}

var stableVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

func claudeCodeRelease(ctx context.Context, s downloadSource) (artifact, error) {
	b, err := s.metadata(ctx, s.url)
	if err != nil {
		return artifact{}, err
	}
	version := strings.TrimSpace(string(b))
	if !stableVersion.MatchString(version) {
		return artifact{}, errNoRelease
	}
	base := strings.TrimSuffix(s.url, "stable") + version + "/"
	var manifest struct {
		Platforms map[string]struct {
			Checksum, Binary string
			Size             int64
		}
	}
	if err = s.readJSON(ctx, base+"manifest.json", &manifest); err != nil {
		return artifact{}, err
	}
	platform := "darwin-" + s.arch
	p := manifest.Platforms[platform]
	if p.Binary != "claude" || p.Checksum == "" || p.Size < 1 {
		return artifact{}, errNoRelease
	}
	return artifact{Link: base + platform + "/claude", Size: p.Size, SHA256: p.Checksum}, nil
}

func nodeLTS(ctx context.Context, s downloadSource) (artifact, error) {
	var releases []struct {
		Version string
		LTS     json.RawMessage
		Files   []string
	}
	if err := s.readJSON(ctx, s.url, &releases); err != nil {
		return artifact{}, err
	}
	// The macOS .pkg is universal. Non-LTS releases have "lts": false.
	for _, r := range releases {
		var codename string
		if json.Unmarshal(r.LTS, &codename) != nil || codename == "" || !slices.Contains(r.Files, "osx-x64-pkg") {
			continue
		}
		if !strings.HasPrefix(r.Version, "v") || !stableVersion.MatchString(r.Version[1:]) {
			return artifact{}, errNoRelease
		}
		base := strings.TrimSuffix(s.url, "index.json") + r.Version + "/"
		return s.withChecksum(ctx, artifact{Link: base + "node-" + r.Version + ".pkg", ChecksumLink: base + "SHASUMS256.txt"})
	}
	return artifact{}, errNoRelease
}

func kdeRelease(mirror string) releaseResolver {
	return func(ctx context.Context, s downloadSource) (artifact, error) {
		b, err := s.metadata(ctx, s.url)
		if err != nil {
			return artifact{}, err
		}
		arch := "x86_64"
		if s.arch == "arm64" {
			arch = "arm64"
		}
		re := regexp.MustCompile(`kdiff3-[0-9]+\.[0-9]+\.[0-9]+-macos-` + arch + `\.dmg`)
		var best [3]int
		var file string
		for _, name := range re.FindAllString(string(b), -1) {
			var version [3]int
			if n, _ := fmt.Sscanf(name, "kdiff3-%d.%d.%d-", &version[0], &version[1], &version[2]); n == 3 && slices.Compare(version[:], best[:]) > 0 {
				best, file = version, name
			}
		}
		if file == "" {
			return artifact{}, errNoRelease
		}
		return s.withChecksum(ctx, artifact{Link: mirror + file, ChecksumLink: s.url + file + ".sha256"})
	}
}

func sublimeRelease(packageURL string) releaseResolver {
	return func(ctx context.Context, s downloadSource) (artifact, error) {
		var data struct {
			Build int `json:"latest_version"`
		}
		if err := s.readJSON(ctx, s.url, &data); err != nil {
			return artifact{}, err
		}
		if data.Build < 1 {
			return artifact{}, errNoRelease
		}
		return artifact{Link: fmt.Sprintf(packageURL, data.Build)}, nil
	}
}
