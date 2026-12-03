package core

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---------------------------------------------------------------- PHP Engine

type phpEngine struct{}

func (p *phpEngine) ID() string   { return "php" }
func (p *phpEngine) Name() string { return "PHP" }
func (p *phpEngine) IsSQL() bool  { return false }

func (p *phpEngine) Detect(dir string) bool {
	return fileExists(filepath.Join(dir, "php.exe")) || fileExists(filepath.Join(dir, "bin", "php.exe"))
}

func (p *phpEngine) ClientBinDir(inst Installation) string {
	if fileExists(filepath.Join(inst.Dir, "bin", "php.exe")) {
		return filepath.Join(inst.Dir, "bin")
	}
	return inst.Dir
}

func (p *phpEngine) DataDir(paths *Paths, _ Installation) string {
	return paths.Www
}

func (p *phpEngine) ConfigFile(paths *Paths, _ Installation) string {
	return filepath.Join(paths.EngineEtc("php"), "php.ini")
}

func (p *phpEngine) RouterFile(paths *Paths) string {
	return filepath.Join(paths.EngineEtc("php"), "router.php")
}

const defaultPhpRouter = `<?php
// Darius DB (Lite Version 0.1.6) - Built-in PHP Development Server Router
// Handles /__darius_www__/* Drag & Drop Website Deployer API and routes all other requests to www/.

$uri = parse_url($_SERVER['REQUEST_URI'] ?? '/', PHP_URL_PATH);
$wwwDir = $_SERVER['DOCUMENT_ROOT'] ?? __DIR__;

if (strpos($uri, '/__darius_www__/') === 0) {
    header('Access-Control-Allow-Origin: *');
    header('Access-Control-Allow-Methods: GET, POST, OPTIONS');
    header('Access-Control-Allow-Headers: *');
    header('Access-Control-Allow-Private-Network: true');
    if (($_SERVER['REQUEST_METHOD'] ?? 'GET') === 'OPTIONS') {
        http_response_code(204);
        exit;
    }
    header('Content-Type: application/json; charset=utf-8');

    $sanitizeSlug = function($s) {
        $s = trim((string)$s);
        $s = preg_replace('/[^a-zA-Z0-9_\-\.]+/', '-', $s);
        return trim($s, '-.');
    };

    if ($uri === '/__darius_www__/sites') {
        $sites = [];
        if (is_dir($wwwDir)) {
            $items = @scandir($wwwDir) ?: [];
            foreach ($items as $name) {
                if ($name === '.' || $name === '..' || strcasecmp($name, 'index.html') === 0 || strpos($name, '.') === 0) {
                    continue;
                }
                $full = $wwwDir . DIRECTORY_SEPARATOR . $name;
                if (is_dir($full)) {
                    $count = 0;
                    $bytes = 0;
                    try {
                        $it = new RecursiveIteratorIterator(
                            new RecursiveDirectoryIterator($full, FilesystemIterator::SKIP_DOTS),
                            RecursiveIteratorIterator::LEAVES_ONLY
                        );
                        foreach ($it as $fi) {
                            if ($fi->isFile()) {
                                $count++;
                                $bytes += $fi->getSize();
                            }
                        }
                    } catch (Throwable $e) {}
                    $sites[] = [
                        'name'  => $name,
                        'url'   => '/' . $name . '/',
                        'isDir' => true,
                        'files' => $count,
                        'bytes' => $bytes,
                    ];
                } elseif (is_file($full)) {
                    $sites[] = [
                        'name'  => $name,
                        'url'   => '/' . $name,
                        'isDir' => false,
                        'files' => 1,
                        'bytes' => (int)@filesize($full),
                    ];
                }
            }
        }
        echo json_encode([
            'wwwDir' => $wwwDir,
            'port'   => (int)($_SERVER['SERVER_PORT'] ?? 9000),
            'sites'  => $sites,
        ]);
        exit;
    }

    if ($uri === '/__darius_www__/delete') {
        $raw = file_get_contents('php://input');
        $req = json_decode($raw, true) ?: [];
        $name = basename(trim((string)($req['name'] ?? '')));
        if ($name === '' || $name === '.' || $name === '..' || strcasecmp($name, 'index.html') === 0) {
            http_response_code(400);
            echo json_encode(['error' => 'invalid site name']);
            exit;
        }
        $target = $wwwDir . DIRECTORY_SEPARATOR . $name;
        if (is_dir($target)) {
            try {
                $it = new RecursiveIteratorIterator(
                    new RecursiveDirectoryIterator($target, FilesystemIterator::SKIP_DOTS),
                    RecursiveIteratorIterator::CHILD_FIRST
                );
                foreach ($it as $fi) {
                    $p = $fi->getRealPath();
                    @chmod($p, 0777);
                    if ($fi->isDir()) @rmdir($p); else @unlink($p);
                }
            } catch (Throwable $e) {}
            @rmdir($target);
        } elseif (is_file($target)) {
            @chmod($target, 0777);
            @unlink($target);
        }
        echo json_encode(['ok' => true]);
        exit;
    }

    if ($uri === '/__darius_www__/upload') {
        $siteName = $sanitizeSlug($_POST['siteName'] ?? '');
        $f = $_FILES['files'] ?? null;
        if (!$f) {
            http_response_code(400);
            echo json_encode(['error' => 'no files uploaded']);
            exit;
        }
        $names = is_array($f['name']) ? $f['name'] : [$f['name']];
        $tmps  = is_array($f['tmp_name']) ? $f['tmp_name'] : [$f['tmp_name']];
        $paths = isset($_POST['paths']) ? (is_array($_POST['paths']) ? $_POST['paths'] : [$_POST['paths']]) : [];

        if (count($names) === 1 && preg_match('/\.zip$/i', (string)$names[0])) {
            if ($siteName === '') {
                $siteName = $sanitizeSlug(preg_replace('/\.zip$/i', '', (string)$names[0]));
            }
            if ($siteName === '') $siteName = 'site-' . date('His');
            $destDir = $wwwDir . DIRECTORY_SEPARATOR . $siteName;
            if (!is_dir($destDir)) @mkdir($destDir, 0777, true);
            $count = 0;
            if (class_exists('ZipArchive')) {
                $za = new ZipArchive();
                if ($za->open($tmps[0]) === true) {
                    $za->extractTo($destDir);
                    $count = $za->numFiles;
                    $za->close();
                }
            } else {
                $cmd = 'powershell -NoProfile -Command "Expand-Archive -LiteralPath ' . escapeshellarg($tmps[0]) . ' -DestinationPath ' . escapeshellarg($destDir) . ' -Force"';
                @exec($cmd);
                $count = 1;
            }
            echo json_encode(['ok' => true, 'site' => $siteName, 'url' => '/' . $siteName . '/', 'count' => $count]);
            exit;
        }

        if ($siteName === '') {
            $firstRel = isset($paths[0]) && $paths[0] !== '' ? $paths[0] : (string)$names[0];
            $firstRel = ltrim(str_replace('\\', '/', $firstRel), '/');
            $parts = explode('/', $firstRel);
            if (count($parts) > 1 && $parts[0] !== '') {
                $siteName = $sanitizeSlug($parts[0]);
            } else {
                $siteName = $sanitizeSlug(pathinfo((string)$names[0], PATHINFO_FILENAME));
            }
            if ($siteName === '' || strcasecmp($siteName, 'index') === 0) {
                $siteName = 'site-' . date('His');
            }
        }

        $destSiteDir = $wwwDir . DIRECTORY_SEPARATOR . $siteName;
        if (!is_dir($destSiteDir)) @mkdir($destSiteDir, 0777, true);

        $count = 0;
        for ($i = 0; $i < count($names); $i++) {
            $tmp = $tmps[$i] ?? '';
            if ($tmp === '' || !is_file($tmp)) continue;
            $rel = isset($paths[$i]) && $paths[$i] !== '' ? $paths[$i] : (string)$names[$i];
            $rel = ltrim(str_replace('\\', '/', $rel), '/');
            if (strpos($rel, '..') !== false) continue;
            if (count($names) === 1 && preg_match('/\.html?$/i', $rel) && strpos($rel, '/') === false) {
                $rel = 'index.html';
            }
            $targetPath = $destSiteDir . DIRECTORY_SEPARATOR . str_replace('/', DIRECTORY_SEPARATOR, $rel);
            $parentDir = dirname($targetPath);
            if (!is_dir($parentDir)) @mkdir($parentDir, 0777, true);
            if (@move_uploaded_file($tmp, $targetPath) || @copy($tmp, $targetPath)) {
                @chmod($targetPath, 0777);
                $count++;
            }
        }
        echo json_encode(['ok' => true, 'site' => $siteName, 'url' => '/' . $siteName . '/', 'count' => $count]);
        exit;
    }

    http_response_code(404);
    echo json_encode(['error' => 'unknown endpoint']);
    exit;
}

$cleanRel = ltrim(str_replace('/', DIRECTORY_SEPARATOR, urldecode($uri)), DIRECTORY_SEPARATOR);
$fullPath = $wwwDir . ($cleanRel !== '' ? DIRECTORY_SEPARATOR . $cleanRel : '');
if (is_dir($fullPath)) {
    foreach (['index.php', 'index.html', 'index.htm'] as $idx) {
        $candidate = rtrim($fullPath, '\\/') . DIRECTORY_SEPARATOR . $idx;
        if (is_file($candidate)) {
            if (substr($idx, -4) === '.php') {
                chdir(dirname($candidate));
                require $candidate;
                return true;
            }
            return false;
        }
    }
}
return false;
`

const defaultPhpIni = `; Darius DB (Lite Version 0.1.6) - Full-Stack PHP + Apache + MariaDB/MySQL Configuration
; DocumentRoot: www/ | Integrated with Apache 2.4, MariaDB (:3306), MySQL (:3307), and Mailpit SMTP (127.0.0.1:1025)

[PHP]
engine = On
short_open_tag = Off
precision = 14
output_buffering = 4096
zlib.output_compression = Off
implicit_flush = Off
serialize_precision = -1
zend.enable_gc = On
expose_php = Off
default_charset = "UTF-8"

max_execution_time = 120
max_input_time = 120
memory_limit = 512M

error_reporting = E_ALL
display_errors = Off
display_startup_errors = Off
log_errors = On

post_max_size = 256M
file_uploads = On
upload_max_filesize = 256M
max_file_uploads = 100

allow_url_fopen = On
allow_url_include = Off
default_socket_timeout = 60

extension_dir = "ext"
zend_extension=opcache
extension=curl
extension=fileinfo
extension=gd
extension=intl
extension=mbstring
extension=mysqli
extension=openssl
extension=pdo_mysql
extension=pdo_pgsql
extension=pdo_sqlite
extension=pgsql
extension=sodium
extension=sqlite3
extension=zip

[opcache]
opcache.enable=1
opcache.enable_cli=1
opcache.memory_consumption=128
opcache.interned_strings_buffer=16
opcache.max_accelerated_files=10000
opcache.revalidate_freq=2
opcache.save_comments=1

[Session]
session.use_strict_mode = 1
session.use_cookies = 1
session.use_only_cookies = 1
session.cookie_httponly = 1
session.cookie_samesite = "Lax"
session.gc_maxlifetime = 1440

[MySQLi]
mysqli.default_host = 127.0.0.1
mysqli.default_port = 3306
mysqli.default_user = root
mysqli.reconnect = Off

[Date]
date.timezone = UTC

[mail function]
; Connects PHP mail() directly to Darius DB Mailpit on 127.0.0.1:1025
SMTP = 127.0.0.1
smtp_port = 1025
sendmail_from = dev@dariusdb.local
`

// SyncManagedPHPIni ensures etc/php/php.ini exists and hardlinks it (copying on cross-volume
// setups) to php.ini inside every DariusDB-managed bin/php/* installation so running
// bin/php/<ver>/php.exe directly from CLI (e.g. php artisan serve/tinker) automatically loads
// DariusDB's managed php.ini without setting global PHPRC or touching external PHP installs.
func SyncManagedPHPIni(paths *Paths) (int, error) {
	if paths == nil || strings.TrimSpace(paths.Root) == "" {
		return 0, nil
	}
	etcIni := filepath.Join(paths.EngineEtc("php"), "php.ini")
	if err := writeIfMissing(etcIni, defaultPhpIni); err != nil {
		return 0, err
	}
	etcInfo, err := os.Stat(etcIni)
	if err != nil {
		return 0, err
	}
	etcBytes, _ := os.ReadFile(etcIni)

	entries, err := os.ReadDir(paths.EngineBin("php"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}

	linked := 0
	var firstErr error
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		instDir := filepath.Join(paths.EngineBin("php"), e.Name())
		for _, dir := range []string{instDir, filepath.Join(instDir, "bin")} {
			if !fileExists(filepath.Join(dir, "php.exe")) {
				continue
			}
			binIni := filepath.Join(dir, "php.ini")
			if binInfo, statErr := os.Stat(binIni); statErr == nil {
				if os.SameFile(etcInfo, binInfo) {
					continue
				}
				if binInfo.Size() > 0 {
					if oldBytes, rErr := os.ReadFile(binIni); rErr == nil && len(etcBytes) > 0 && string(oldBytes) != string(etcBytes) {
						_ = os.WriteFile(binIni+".bak", oldBytes, 0o644)
					}
				}
				_ = os.Remove(binIni)
			}
			if linkErr := os.Link(etcIni, binIni); linkErr == nil {
				linked++
			} else if len(etcBytes) > 0 {
				if wErr := os.WriteFile(binIni, etcBytes, 0o644); wErr == nil {
					linked++
				} else if firstErr == nil {
					firstErr = wErr
				}
			} else if firstErr == nil {
				firstErr = linkErr
			}
		}
	}
	return linked, firstErr
}

func (p *phpEngine) Prepare(ctx context.Context, paths *Paths, inst Installation, s EngineSettings, logf func(string)) error {
	if _, err := SyncManagedPHPIni(paths); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p.RouterFile(paths)), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p.RouterFile(paths), []byte(strings.ReplaceAll(defaultPhpRouter, "\n", "\r\n")), 0o644); err != nil {
		return err
	}
	if err := os.MkdirAll(paths.Www, 0o755); err != nil {
		return err
	}
	ensureWwwIndex(paths.Www)
	return nil
}

func (p *phpEngine) Start(paths *Paths, inst Installation, s EngineSettings) (*StartSpec, error) {
	phpExe := filepath.Join(inst.Dir, "php.exe")
	if !fileExists(phpExe) {
		phpExe = filepath.Join(inst.Dir, "bin", "php.exe")
	}
	if !fileExists(phpExe) {
		return nil, errors.New("php.exe not found in " + inst.Dir)
	}
	if !HasVCRedistX64() && !dirHasVCRuntime(filepath.Dir(phpExe)) {
		return nil, missingVCRedistError(p.Name())
	}
	_, _ = SyncManagedPHPIni(paths)
	_ = os.MkdirAll(filepath.Dir(p.RouterFile(paths)), 0o755)
	_ = os.WriteFile(p.RouterFile(paths), []byte(strings.ReplaceAll(defaultPhpRouter, "\n", "\r\n")), 0o644)

	extDir := filepath.Join(filepath.Dir(phpExe), "ext")
	args := []string{
		"-S", fmt.Sprintf("127.0.0.1:%d", s.Port),
		"-t", paths.Www,
		"-c", p.ConfigFile(paths, inst),
		"-d", "upload_max_filesize=256M",
		"-d", "post_max_size=256M",
		"-d", "max_file_uploads=100",
		"-d", "memory_limit=512M",
	}
	if dirExists(extDir) {
		args = append(args, "-d", fmt.Sprintf("extension_dir=%s", extDir))
	}
	args = append(args, p.RouterFile(paths))
	cmd := exec.Command(phpExe, args...)
	cmd.Dir = paths.Www
	return &StartSpec{Cmd: cmd}, nil
}

func (p *phpEngine) Stop(paths *Paths, inst Installation, s EngineSettings) error {
	return fmt.Errorf("use process termination")
}

func (p *phpEngine) PidOf(paths *Paths, inst Installation) int { return 0 }

var (
	sysPHPMu      sync.Mutex
	sysPHPCached  Installation
	sysPHPFound   bool
	sysPHPChecked time.Time
)

func detectSystemPHP() (Installation, bool) {
	sysPHPMu.Lock()
	if !sysPHPChecked.IsZero() && time.Since(sysPHPChecked) < sysDetectCacheTTL {
		inst, ok := sysPHPCached, sysPHPFound
		sysPHPMu.Unlock()
		return inst, ok
	}
	sysPHPMu.Unlock()

	candidates := []string{}
	if pathExe, err := exec.LookPath("php.exe"); err == nil && pathExe != "" {
		candidates = append(candidates, filepath.Dir(pathExe))
	}
	for _, pat := range []string{`C:\php*`, `C:\tools\php*`, `C:\Program Files\PHP*`} {
		if matches, err := filepath.Glob(pat); err == nil {
			candidates = append(candidates, matches...)
		}
	}
	var foundInst Installation
	var found bool
	for _, dir := range candidates {
		exe := filepath.Join(dir, "php.exe")
		if !fileExists(exe) {
			continue
		}
		ver := "8.4.0"
		ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		cmd := exec.CommandContext(ctx, exe, "-r", "echo PHP_VERSION;")
		hideWindow(cmd)
		if out, err := cmd.Output(); err == nil {
			if v := strings.TrimSpace(string(out)); v != "" {
				ver = parseVersion(v)
			}
		}
		cancel()
		foundInst = Installation{
			Engine:  "php",
			Name:    "php-" + ver,
			Version: ver,
			Dir:     dir,
		}
		found = true
		break
	}

	sysPHPMu.Lock()
	sysPHPCached, sysPHPFound, sysPHPChecked = foundInst, found, time.Now()
	sysPHPMu.Unlock()
	return foundInst, found
}

// ---------------------------------------------------------------- Mailpit Engine

type mailpitEngine struct{}

func (m *mailpitEngine) ID() string   { return "mailpit" }
func (m *mailpitEngine) Name() string { return "Mailpit" }
func (m *mailpitEngine) IsSQL() bool  { return false }

func (m *mailpitEngine) Detect(dir string) bool {
	return fileExists(filepath.Join(dir, "mailpit.exe")) || fileExists(filepath.Join(dir, "bin", "mailpit.exe"))
}

func (m *mailpitEngine) ClientBinDir(inst Installation) string {
	if fileExists(filepath.Join(inst.Dir, "bin", "mailpit.exe")) {
		return filepath.Join(inst.Dir, "bin")
	}
	return inst.Dir
}

func (m *mailpitEngine) DataDir(p *Paths, _ Installation) string {
	return filepath.Join(p.Data, "mailpit")
}

func (m *mailpitEngine) ConfigFile(p *Paths, _ Installation) string {
	return filepath.Join(p.EngineEtc("mailpit"), "mailpit.conf")
}

const defaultMailpitConf = `# Darius DB (Lite Version 0.1.6) - Mailpit Email Testing Server Configuration
# Captures all local outgoing emails via SMTP and displays them in the Web Inbox UI.
http_port = 8025
smtp_port = 1025
bind_addr = 127.0.0.1
max_messages = 500
`

func (m *mailpitEngine) Prepare(ctx context.Context, p *Paths, inst Installation, s EngineSettings, logf func(string)) error {
	if err := writeIfMissing(m.ConfigFile(p, inst), defaultMailpitConf); err != nil {
		return err
	}
	return os.MkdirAll(m.DataDir(p, inst), 0o755)
}

func (m *mailpitEngine) Start(p *Paths, inst Installation, s EngineSettings) (*StartSpec, error) {
	mpExe := filepath.Join(inst.Dir, "mailpit.exe")
	if !fileExists(mpExe) {
		mpExe = filepath.Join(inst.Dir, "bin", "mailpit.exe")
	}
	if fileExists(mpExe) {
		dbFile := filepath.Join(m.DataDir(p, inst), "mailpit.db")
		cmd := exec.Command(mpExe,
			"--listen", fmt.Sprintf("127.0.0.1:%d", s.Port),
			"--smtp", "127.0.0.1:1025",
			"--database", dbFile,
		)
		cmd.Dir = inst.Dir
		return &StartSpec{Cmd: cmd}, nil
	}

	// Built-in portable Mailpit server mode (zero-download instant SMTP + Web Inbox)
	selfExe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(selfExe, "--mailpit",
		"--port", strconv.Itoa(s.Port),
		"--smtp", "1025",
		"--data", m.DataDir(p, inst),
	)
	cmd.Dir = p.Root
	return &StartSpec{Cmd: cmd}, nil
}

func (m *mailpitEngine) Stop(p *Paths, inst Installation, s EngineSettings) error {
	return fmt.Errorf("use process termination")
}

func (m *mailpitEngine) PidOf(p *Paths, inst Installation) int { return 0 }

func detectBuiltinMailpit(p *Paths) Installation {
	return Installation{
		Engine:  "mailpit",
		Name:    "mailpit-lite-1.22",
		Version: "1.22.0",
		Dir:     p.Root,
	}
}

// ---------------------------------------------------------------- Built-in Mailpit Server (SMTP :1025 + Web UI :8025)

type MailAttachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	ContentID   string `json:"contentId,omitempty"`
	Size        int    `json:"size"`
	DataBase64  string `json:"dataBase64,omitempty"`
	Inline      bool   `json:"inline,omitempty"`
}

type CapturedMail struct {
	ID          string            `json:"id"`
	From        string            `json:"from"`
	To          []string          `json:"to"`
	Cc          []string          `json:"cc,omitempty"`
	Subject     string            `json:"subject"`
	Date        string            `json:"date"`
	Size        int               `json:"size"`
	Body        string            `json:"body"`
	Text        string            `json:"text,omitempty"`
	HTML        string            `json:"html,omitempty"`
	Attachments []MailAttachment  `json:"attachments,omitempty"`
	Raw         string            `json:"raw"`
	Headers     map[string]string `json:"headers"`
	CreatedAt   string            `json:"createdAt"`
	Read        bool              `json:"read,omitempty"`
}

const maxStoredAttachmentBytes = 5 * 1024 * 1024 // 5 MB cap per stored attachment

var reHTMLTagStrip = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>|<[^>]+>`)

func decodeMIMEHeader(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || !strings.Contains(s, "=?") {
		return s
	}
	dec := mime.WordDecoder{
		CharsetReader: func(charset string, input io.Reader) (io.Reader, error) {
			return input, nil
		},
	}
	if decoded, err := dec.DecodeHeader(s); err == nil && decoded != "" {
		return decoded
	}
	return s
}

func decodeTransferEncoding(encoding string, data []byte) []byte {
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case "quoted-printable":
		if out, err := io.ReadAll(quotedprintable.NewReader(bytes.NewReader(data))); err == nil {
			return out
		}
	case "base64":
		cleaned := strings.Map(func(r rune) rune {
			if r == '\r' || r == '\n' || r == ' ' || r == '\t' {
				return -1
			}
			return r
		}, string(data))
		if out, err := base64.StdEncoding.DecodeString(cleaned); err == nil {
			return out
		}
		if out, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(cleaned, "=")); err == nil {
			return out
		}
	}
	return data
}

type parsedMIMEPayload struct {
	text        []string
	html        []string
	attachments []MailAttachment
}

func walkMIMEPart(contentType, transferEncoding, contentDisposition, contentID string, body []byte, depth int, res *parsedMIMEPayload) {
	if depth > 8 || len(body) == 0 {
		return
	}
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType == "" {
		mediaType = "text/plain"
		params = map[string]string{}
	}
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))

	if strings.HasPrefix(mediaType, "multipart/") {
		boundary := params["boundary"]
		if boundary == "" {
			return
		}
		mr := multipart.NewReader(bytes.NewReader(body), boundary)
		for {
			part, perr := mr.NextPart()
			if perr != nil {
				break
			}
			partData, _ := io.ReadAll(io.LimitReader(part, 20<<20))
			walkMIMEPart(
				part.Header.Get("Content-Type"),
				part.Header.Get("Content-Transfer-Encoding"),
				part.Header.Get("Content-Disposition"),
				part.Header.Get("Content-ID"),
				partData,
				depth+1,
				res,
			)
			_ = part.Close()
		}
		return
	}

	decoded := decodeTransferEncoding(transferEncoding, body)
	dispType, dispParams, _ := mime.ParseMediaType(contentDisposition)
	dispType = strings.ToLower(strings.TrimSpace(dispType))
	filename := decodeMIMEHeader(dispParams["filename"])
	if filename == "" {
		filename = decodeMIMEHeader(params["name"])
	}
	cid := strings.Trim(strings.TrimSpace(contentID), "<>")

	isExplicitAttachment := dispType == "attachment" || (filename != "" && mediaType != "text/plain" && mediaType != "text/html")
	if isExplicitAttachment || cid != "" || (mediaType != "text/plain" && mediaType != "text/html") {
		if filename == "" {
			if cid != "" {
				filename = cid
			} else {
				filename = "attachment"
			}
		}
		att := MailAttachment{
			Filename:    filename,
			ContentType: mediaType,
			ContentID:   cid,
			Size:        len(decoded),
			Inline:      cid != "" || dispType == "inline",
		}
		if len(decoded) <= maxStoredAttachmentBytes {
			att.DataBase64 = base64.StdEncoding.EncodeToString(decoded)
		}
		res.attachments = append(res.attachments, att)
		return
	}

	textVal := strings.TrimSpace(string(decoded))
	if textVal == "" {
		return
	}
	if mediaType == "text/html" {
		res.html = append(res.html, textVal)
	} else {
		res.text = append(res.text, textVal)
	}
}

func inlineCIDImages(html string, attachments []MailAttachment) string {
	if html == "" || len(attachments) == 0 {
		return html
	}
	out := html
	for _, att := range attachments {
		if att.ContentID == "" || att.DataBase64 == "" {
			continue
		}
		ct := att.ContentType
		if ct == "" {
			ct = "application/octet-stream"
		}
		dataURI := "data:" + ct + ";base64," + att.DataBase64
		re := regexp.MustCompile(`(?i)cid:` + regexp.QuoteMeta(att.ContentID))
		out = re.ReplaceAllString(out, dataURI)
	}
	return out
}

func looksLikeHTMLDoc(s string) bool {
	trimmed := strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(trimmed, "<!doctype html") ||
		strings.HasPrefix(trimmed, "<html") ||
		(strings.Contains(trimmed, "<table") && strings.Contains(trimmed, "</table>")) ||
		(strings.Contains(trimmed, "<body") && strings.Contains(trimmed, "</body>"))
}

func stripHTMLSummary(html string) string {
	clean := reHTMLTagStrip.ReplaceAllString(html, " ")
	fields := strings.Fields(clean)
	return strings.Join(fields, " ")
}

func splitAddressList(raw string) []string {
	raw = decodeMIMEHeader(raw)
	if raw == "" {
		return nil
	}
	if list, err := mail.ParseAddressList(raw); err == nil && len(list) > 0 {
		out := make([]string, 0, len(list))
		for _, a := range list {
			if a.Name != "" {
				out = append(out, fmt.Sprintf("%s <%s>", a.Name, a.Address))
			} else {
				out = append(out, a.Address)
			}
		}
		return out
	}
	parts := strings.Split(raw, ",")
	var out []string
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// hydrateCapturedMail parses Raw RFC 5322/MIME content into decoded Subject, From,
// Text, HTML (with inline CID data URIs), Attachments, and Headers.
func hydrateCapturedMail(m *CapturedMail) {
	if m == nil || strings.TrimSpace(m.Raw) == "" {
		return
	}
	hdrs := map[string]string{}
	parsed, err := mail.ReadMessage(strings.NewReader(m.Raw))
	if err != nil {
		if idx := strings.Index(m.Raw, "\r\n\r\n"); idx != -1 {
			m.Body = strings.TrimSpace(m.Raw[idx+4:])
			m.Text = m.Body
		} else if idx := strings.Index(m.Raw, "\n\n"); idx != -1 {
			m.Body = strings.TrimSpace(m.Raw[idx+2:])
			m.Text = m.Body
		}
		return
	}
	for k, v := range parsed.Header {
		hdrs[k] = decodeMIMEHeader(strings.Join(v, ", "))
	}
	m.Headers = hdrs
	if s := decodeMIMEHeader(parsed.Header.Get("Subject")); s != "" {
		m.Subject = s
	} else if m.Subject == "" {
		m.Subject = "(No Subject)"
	}
	if f := decodeMIMEHeader(parsed.Header.Get("From")); f != "" {
		m.From = f
	}
	if len(m.To) == 0 {
		if toHdr := parsed.Header.Get("To"); toHdr != "" {
			m.To = splitAddressList(toHdr)
		}
	}
	if ccHdr := parsed.Header.Get("Cc"); ccHdr != "" {
		m.Cc = splitAddressList(ccHdr)
	}

	rawBody, _ := io.ReadAll(io.LimitReader(parsed.Body, 25<<20))
	res := &parsedMIMEPayload{}
	walkMIMEPart(
		parsed.Header.Get("Content-Type"),
		parsed.Header.Get("Content-Transfer-Encoding"),
		parsed.Header.Get("Content-Disposition"),
		parsed.Header.Get("Content-ID"),
		rawBody,
		0,
		res,
	)

	m.Text = strings.TrimSpace(strings.Join(res.text, "\n\n"))
	m.HTML = inlineCIDImages(strings.TrimSpace(strings.Join(res.html, "\n")), res.attachments)
	m.Attachments = res.attachments

	if m.HTML == "" && m.Text != "" && looksLikeHTMLDoc(m.Text) {
		m.HTML = m.Text
	}
	if m.Text != "" {
		m.Body = m.Text
	} else if m.HTML != "" {
		m.Body = stripHTMLSummary(m.HTML)
	} else {
		m.Body = strings.TrimSpace(string(rawBody))
		m.Text = m.Body
	}
}

type mailStore struct {
	mu       sync.Mutex
	filePath string
	msgs     []CapturedMail
	nextSeq  uint64
}

func loadMailStore(dataDir string) *mailStore {
	_ = os.MkdirAll(dataDir, 0o755)
	fp := filepath.Join(dataDir, "messages.json")
	ms := &mailStore{filePath: fp, msgs: []CapturedMail{}}
	if b, err := os.ReadFile(fp); err == nil {
		_ = json.Unmarshal(b, &ms.msgs)
	}
	// Backfill MIME-decoded HTML/Text/Attachments for messages saved by older versions.
	upgraded := false
	for i := range ms.msgs {
		if ms.msgs[i].Raw != "" && ms.msgs[i].HTML == "" && ms.msgs[i].Text == "" {
			hydrateCapturedMail(&ms.msgs[i])
			upgraded = true
		}
	}
	if upgraded {
		ms.saveLocked()
	}
	return ms
}

func (ms *mailStore) saveLocked() {
	if b, err := json.MarshalIndent(ms.msgs, "", "  "); err == nil {
		_ = os.WriteFile(ms.filePath, b, 0o644)
	}
}

func (ms *mailStore) add(from string, to []string, raw string) CapturedMail {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	now := time.Now()
	ms.nextSeq++
	m := CapturedMail{
		ID:        fmt.Sprintf("msg-%d-%d", now.UnixNano(), ms.nextSeq),
		From:      from,
		To:        to,
		Subject:   "(No Subject)",
		Date:      now.Format("2006-01-02 15:04:05"),
		Size:      len(raw),
		Body:      raw,
		Raw:       raw,
		Headers:   map[string]string{},
		CreatedAt: now.Format(time.RFC3339),
		Read:      false,
	}
	hydrateCapturedMail(&m)
	ms.msgs = append([]CapturedMail{m}, ms.msgs...)
	if len(ms.msgs) > 500 {
		ms.msgs = ms.msgs[:500]
	}
	ms.saveLocked()
	return m
}

func (ms *mailStore) list() []CapturedMail {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	out := make([]CapturedMail, len(ms.msgs))
	copy(out, ms.msgs)
	return out
}

func (ms *mailStore) get(id string) (CapturedMail, bool) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	for _, m := range ms.msgs {
		if m.ID == id {
			return m, true
		}
	}
	return CapturedMail{}, false
}

func (ms *mailStore) markRead(id string) {
	ms.markReadIDs([]string{id})
}

func (ms *mailStore) markReadIDs(ids []string) {
	if len(ids) == 0 {
		return
	}
	want := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id != "" {
			want[id] = true
		}
	}
	if len(want) == 0 {
		return
	}
	ms.mu.Lock()
	defer ms.mu.Unlock()
	changed := false
	for i := range ms.msgs {
		if want[ms.msgs[i].ID] && !ms.msgs[i].Read {
			ms.msgs[i].Read = true
			changed = true
		}
	}
	if changed {
		ms.saveLocked()
	}
}

func (ms *mailStore) markAllRead() {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	changed := false
	for i := range ms.msgs {
		if !ms.msgs[i].Read {
			ms.msgs[i].Read = true
			changed = true
		}
	}
	if changed {
		ms.saveLocked()
	}
}

func (ms *mailStore) clear() {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.msgs = []CapturedMail{}
	ms.saveLocked()
}

func (ms *mailStore) deleteID(id string) {
	ms.deleteIDs([]string{id})
}

func (ms *mailStore) deleteIDs(ids []string) int {
	if len(ids) == 0 {
		return 0
	}
	drop := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id != "" {
			drop[id] = true
		}
	}
	if len(drop) == 0 {
		return 0
	}
	ms.mu.Lock()
	defer ms.mu.Unlock()
	kept := make([]CapturedMail, 0, len(ms.msgs))
	removed := 0
	for _, m := range ms.msgs {
		if drop[m.ID] {
			removed++
			continue
		}
		kept = append(kept, m)
	}
	if removed > 0 {
		ms.msgs = kept
		ms.saveLocked()
	}
	return removed
}

func sanitizeDownloadFilename(name, fallback string) string {
	clean := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			return r
		}
		if r == ' ' {
			return '-'
		}
		return -1
	}, strings.TrimSpace(name))
	clean = strings.Trim(clean, ".-")
	if clean == "" {
		return fallback
	}
	if len(clean) > 64 {
		clean = clean[:64]
	}
	return clean
}

// RunBuiltInMailpit runs the local SMTP capture server (:1025) and Web Inbox UI (:8025).
func RunBuiltInMailpit(args []string) int {
	httpPort := 8025
	smtpPort := 1025
	dataDir := filepath.Join(ResolveRoot(), "data", "mailpit")
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--port":
			if i+1 < len(args) {
				if p, err := strconv.Atoi(args[i+1]); err == nil && p > 0 {
					httpPort = p
				}
				i++
			}
		case "--smtp":
			if i+1 < len(args) {
				if p, err := strconv.Atoi(args[i+1]); err == nil && p > 0 {
					smtpPort = p
				}
				i++
			}
		case "--data":
			if i+1 < len(args) {
				dataDir = args[i+1]
				i++
			}
		}
	}

	store := loadMailStore(dataDir)

	// 1. Start SMTP listener on 127.0.0.1:smtpPort
	smtpAddr := fmt.Sprintf("127.0.0.1:%d", smtpPort)
	ln, err := net.Listen("tcp", smtpAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[mailpit] SMTP listen error on %s: %v\n", smtpAddr, err)
	} else {
		fmt.Fprintf(os.Stdout, "[mailpit] SMTP server listening on %s\n", smtpAddr)
		go func() {
			for {
				conn, err := ln.Accept()
				if err != nil {
					return
				}
				go handleSMTPConn(conn, store)
			}
		}()
	}

	// 2. Start Web Inbox UI on 127.0.0.1:httpPort
	mux := http.NewServeMux()
	mux.HandleFunc("/api/messages", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"smtpPort": smtpPort,
			"httpPort": httpPort,
			"messages": store.list(),
		})
	})
	mux.HandleFunc("/api/mark-read", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID  string   `json:"id"`
			IDs []string `json:"ids"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		ids := req.IDs
		if req.ID != "" {
			ids = append(ids, req.ID)
		}
		store.markReadIDs(ids)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/mark-all-read", func(w http.ResponseWriter, r *http.Request) {
		store.markAllRead()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/clear", func(w http.ResponseWriter, r *http.Request) {
		store.clear()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/delete", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID  string   `json:"id"`
			IDs []string `json:"ids"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		ids := req.IDs
		if req.ID != "" {
			ids = append(ids, req.ID)
		}
		deleted := store.deleteIDs(ids)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": true, "deleted": deleted})
	})
	mux.HandleFunc("/api/message/", func(w http.ResponseWriter, r *http.Request) {
		rel := strings.TrimPrefix(r.URL.Path, "/api/message/")
		parts := strings.Split(strings.Trim(rel, "/"), "/")
		if len(parts) < 2 {
			http.NotFound(w, r)
			return
		}
		m, ok := store.get(parts[0])
		if !ok {
			http.NotFound(w, r)
			return
		}
		switch parts[1] {
		case "download":
			fname := sanitizeDownloadFilename(m.Subject, m.ID) + ".eml"
			w.Header().Set("Content-Type", "message/rfc822")
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fname))
			_, _ = w.Write([]byte(m.Raw))
		case "attachment":
			if len(parts) < 3 {
				http.NotFound(w, r)
				return
			}
			idx, err := strconv.Atoi(parts[2])
			if err != nil || idx < 0 || idx >= len(m.Attachments) {
				http.NotFound(w, r)
				return
			}
			att := m.Attachments[idx]
			rawBytes, decErr := base64.StdEncoding.DecodeString(att.DataBase64)
			if decErr != nil {
				http.Error(w, "attachment payload unavailable", http.StatusNotFound)
				return
			}
			ct := att.ContentType
			if ct == "" {
				ct = "application/octet-stream"
			}
			w.Header().Set("Content-Type", ct)
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, sanitizeDownloadFilename(att.Filename, "attachment.bin")))
			_, _ = w.Write(rawBytes)
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("/api/send-test", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		boundary := "DariusDBMailpitBoundary7f3a"
		portStr := strconv.Itoa(smtpPort)
		msg := "From: Darius DB <no-reply@dariusdb.local>\r\n" +
			"To: developer@localhost\r\n" +
			"Subject: Welcome to Darius DB (Lite Version 0.1.6) Mailpit!\r\n" +
			"Date: " + time.Now().Format(time.RFC1123Z) + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n\r\n" +
			"--" + boundary + "\r\n" +
			"Content-Type: text/plain; charset=utf-8\r\n" +
			"Content-Transfer-Encoding: 8bit\r\n\r\n" +
			"Hello from Darius DB (Lite Version 0.1.6) Mailpit!\r\n\r\n" +
			"Your local SMTP email capture server is running on 127.0.0.1:" + portStr + ".\r\n" +
			"Any HTML or Plain Text emails sent from Laravel, PHP mail(), ASP.NET, Node.js, or Python will appear here with full HTML/CSS rendering.\r\n\r\n" +
			"Web Inbox: http://localhost:" + strconv.Itoa(httpPort) + "/\r\n\r\n" +
			"— Created by Darius Cumpio (MIT Open Source)\r\n\r\n" +
			"--" + boundary + "\r\n" +
			"Content-Type: text/html; charset=utf-8\r\n" +
			"Content-Transfer-Encoding: 8bit\r\n\r\n" +
			`<!DOCTYPE html><html lang="en"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1.0"></head>` +
			`<body style="margin:0;padding:32px 16px;background:#f4f6fa;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#1e293b;">` +
			`<table role="presentation" width="100%" cellpadding="0" cellspacing="0"><tr><td align="center">` +
			`<table role="presentation" width="560" cellpadding="0" cellspacing="0" style="max-width:560px;width:100%;background:#ffffff;border:1px solid #e2e8f0;border-radius:12px;overflow:hidden;box-shadow:0 4px 16px rgba(15,23,42,0.06);">` +
			`<tr><td style="background:linear-gradient(135deg,#0f2942,#0d9488);padding:24px 32px;color:#ffffff;">` +
			`<div style="font-size:12px;letter-spacing:0.08em;text-transform:uppercase;opacity:0.85;font-weight:600;">Darius DB Local Stack</div>` +
			`<div style="font-size:21px;font-weight:700;margin-top:4px;">Mailpit HTML &amp; SMTP Ready</div>` +
			`</td></tr>` +
			`<tr><td style="padding:28px 32px;font-size:15px;line-height:1.6;color:#334155;">` +
			`<p style="margin:0 0 14px;">Hello developer,</p>` +
			`<p style="margin:0 0 18px;">Your built-in <strong>Darius DB Mailpit</strong> server is listening on <code style="background:#f1f5f9;padding:2px 6px;border-radius:4px;color:#0f766e;font-size:13px;">127.0.0.1:` + portStr + `</code>. Multipart MIME, quoted-printable, base64, inline CSS, responsive layouts, and clickable links are rendered automatically.</p>` +
			`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;margin:18px 0;"><tr><td style="padding:14px 16px;font-family:Consolas,monospace;font-size:12.5px;color:#0f172a;line-height:1.7;">MAIL_MAILER=smtp<br>MAIL_HOST=127.0.0.1<br>MAIL_PORT=` + portStr + `<br>MAIL_ENCRYPTION=null</td></tr></table>` +
			`<p style="margin:22px 0;text-align:center;"><a href="http://localhost:` + strconv.Itoa(httpPort) + `/" target="_blank" style="display:inline-block;background:#0d9488;color:#ffffff;text-decoration:none;font-weight:600;padding:11px 24px;border-radius:8px;font-size:14px;">Open Mailpit Inbox</a></p>` +
			`<p style="margin:18px 0 0;font-size:13px;color:#64748b;">Switch between <strong>HTML</strong>, <strong>Text</strong>, <strong>HTML Source</strong>, <strong>Headers</strong>, <strong>Links</strong>, and <strong>Raw</strong> tabs above, or preview Desktop / Tablet / Mobile widths.</p>` +
			`</td></tr>` +
			`<tr><td style="padding:16px 32px;background:#f8fafc;border-top:1px solid #e2e8f0;font-size:12px;color:#94a3b8;text-align:center;">&copy; 2026 Darius DB (Lite Version 0.1.6) &middot; Created by Darius Cumpio</td></tr>` +
			`</table></td></tr></table></body></html>` + "\r\n\r\n" +
			"--" + boundary + "--\r\n"
		if err := smtp.SendMail(smtpAddr, nil, "no-reply@dariusdb.local", []string{"developer@localhost"}, []byte(msg)); err != nil {
			store.add("Darius DB <no-reply@dariusdb.local>", []string{"developer@localhost"}, msg)
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write([]byte(dariusBrandSVG))
	})
	mux.HandleFunc("/favicon.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write([]byte(dariusBrandSVG))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(mailpitWebUIHTML))
	})

	httpAddr := fmt.Sprintf("127.0.0.1:%d", httpPort)
	fmt.Fprintf(os.Stdout, "[mailpit] Web Inbox UI listening at http://localhost:%d/\n", httpPort)
	if err := http.ListenAndServe(httpAddr, mux); err != nil {
		fmt.Fprintf(os.Stderr, "[mailpit] HTTP error: %v\n", err)
		return 1
	}
	return 0
}

func handleSMTPConn(conn net.Conn, store *mailStore) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Minute))
	r := bufio.NewReader(conn)
	writeLine := func(s string) {
		_, _ = conn.Write([]byte(s + "\r\n"))
	}

	writeLine("220 dariusdb.local ESMTP Darius DB Mailpit Ready")
	var from string
	var to []string
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		trimmed := strings.TrimRight(line, "\r\n")
		upper := strings.ToUpper(trimmed)

		switch {
		case strings.HasPrefix(upper, "EHLO") || strings.HasPrefix(upper, "HELO"):
			writeLine("250-dariusdb.local Hello")
			writeLine("250-SIZE 20971520")
			writeLine("250 8BITMIME")
		case strings.HasPrefix(upper, "MAIL FROM:"):
			from = strings.Trim(strings.TrimSpace(trimmed[10:]), "<>")
			writeLine("250 2.1.0 OK")
		case strings.HasPrefix(upper, "RCPT TO:"):
			rcpt := strings.Trim(strings.TrimSpace(trimmed[8:]), "<>")
			to = append(to, rcpt)
			writeLine("250 2.1.5 OK")
		case upper == "DATA":
			writeLine("354 End data with <CR><LF>.<CR><LF>")
			var data strings.Builder
			for {
				dline, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimRight(dline, "\r\n") == "." {
					break
				}
				if strings.HasPrefix(dline, "..") {
					dline = dline[1:]
				}
				data.WriteString(dline)
			}
			store.add(from, to, data.String())
			from = ""
			to = nil
			writeLine("250 2.0.0 OK: message queued in Darius DB Mailpit")
		case upper == "RSET":
			from = ""
			to = nil
			writeLine("250 2.0.0 OK")
		case upper == "NOOP":
			writeLine("250 2.0.0 OK")
		case upper == "QUIT":
			writeLine("221 2.0.0 Bye")
			return
		default:
			writeLine("250 OK")
		}
	}
}
