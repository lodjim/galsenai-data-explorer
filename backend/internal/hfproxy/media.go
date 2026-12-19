package hfproxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const mediaUserAgent = "galsenai-data-explorer/1.0 (media proxy)"

var (
	rangePattern       = regexp.MustCompile(`^bytes=\d*-\d*(?:,\s*\d*-\d*){0,4}$`)
	errBlockedAddress  = errors.New("hfproxy: refusing to dial a non-public address")
	errBlockedRedirect = errors.New("hfproxy: redirect target is not an allowed media host")
)

// AllowedMediaURL reports whether u is a Hugging Face asset URL the proxy may
// fetch: HTTPS on the default port, no credentials, and a huggingface.co or
// hf.co host. Media URLs come from datasets-server rows, never from callers.
func AllowedMediaURL(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	if port := u.Port(); port != "" && port != "443" {
		return false
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	return host == "huggingface.co" || strings.HasSuffix(host, ".huggingface.co") ||
		host == "hf.co" || strings.HasSuffix(host, ".hf.co")
}

// publicIP reports whether ip is a globally routable unicast address.
func publicIP(ip net.IP) bool {
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() || ip.IsMulticast() {
		return false
	}
	// Carrier-grade NAT (100.64.0.0/10) is not covered by IsPrivate.
	if v4 := ip.To4(); v4 != nil && v4[0] == 100 && v4[1]&0xc0 == 64 {
		return false
	}
	return true
}

// newMediaClient builds the HTTP client for media assets. The dialer checks the
// resolved address of every connection, so DNS answers pointing at internal
// networks are refused; redirects must stay on allowlisted hosts.
func newMediaClient(allow func(*url.URL) bool) *http.Client {
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if !publicIP(net.ParseIP(host)) {
				return errBlockedAddress
			}
			return nil
		},
	}
	transport := &http.Transport{
		Proxy:                 nil, // never route media through an environment proxy
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          32,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
	}
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("hfproxy: too many media redirects")
			}
			if !allow(req.URL) {
				return errBlockedRedirect
			}
			return nil
		},
	}
}

// MediaStream is an upstream media response ready to be copied to the client.
type MediaStream struct {
	Status        int
	ContentType   string
	ContentLength string
	ContentRange  string
	AcceptRanges  string
	ETag          string
	LastModified  string
	Filename      string
	Body          io.ReadCloser
}

// Media resolves the asset behind a row cell and opens it, forwarding a valid
// Range header so players can seek.
func (s *Service) Media(ctx context.Context, namespace, name, config, split string, rowIdx int64, column, rangeHeader string) (*MediaStream, error) {
	if rowIdx < 0 || rowIdx > MaxRowOffset {
		return nil, invalidParam("row_idx", fmt.Sprintf("must be an integer between 0 and %d", MaxRowOffset))
	}
	if column == "" || len(column) > 200 {
		return nil, invalidParam("column", "is required and must be at most 200 characters")
	}
	ds, err := s.resolve(ctx, namespace, name, config, split)
	if err != nil {
		return nil, err
	}
	key := mediaKey(ds, config, split, rowIdx, column)
	src, cached := s.cachedMedia(key)
	if !cached {
		if src, err = s.lookupMedia(ctx, ds, config, split, rowIdx, column, false); err != nil {
			return nil, err
		}
	}
	stream, expired, err := s.openMedia(ctx, src, rangeHeader)
	if expired {
		// Signed asset URLs expire; refetch the row once for a fresh one.
		s.media.delete(key)
		if src, err = s.lookupMedia(ctx, ds, config, split, rowIdx, column, true); err != nil {
			return nil, err
		}
		stream, _, err = s.openMedia(ctx, src, rangeHeader)
	}
	if err != nil {
		return nil, err
	}
	stream.Filename = mediaFilename(ds.Name, split, rowIdx, column, src.URL)
	return stream, nil
}

func (s *Service) cachedMedia(key string) (mediaSource, bool) {
	value, ok := s.media.get(key)
	if !ok {
		return mediaSource{}, false
	}
	src, ok := value.(mediaSource)
	return src, ok && src.URL != ""
}

// lookupMedia reads the cell from the single-row page (cached like any page).
// fresh evicts that page first, to obtain newly signed asset URLs.
func (s *Service) lookupMedia(ctx context.Context, ds Dataset, config, split string, rowIdx int64, column string, fresh bool) (mediaSource, error) {
	window := RowWindow{Offset: int(rowIdx), Length: 1}
	if fresh {
		s.cache.delete("rows\x1f" + s.rowsKey(ds, config, split, window))
	}
	page, err := s.rows(ctx, ds, config, split, window)
	if err != nil {
		return mediaSource{}, err
	}
	isMediaColumn := false
	for _, feature := range page.Features {
		if feature.Name == column && mediaKind(feature) != "" {
			isMediaColumn = true
		}
	}
	if !isMediaColumn {
		return mediaSource{}, invalidParam("column", "must be an audio, image, or video column")
	}
	if src, ok := page.sources[strconv.FormatInt(rowIdx, 10)+"\x1f"+column]; ok && src.URL != "" {
		return src, nil
	}
	return mediaSource{}, &Error{Status: http.StatusNotFound, Code: "media_not_found", Message: "This row has no media in that column."}
}

// openMedia requests the asset. expired reports an upstream 403/404/410, which
// for signed URLs usually means the signature lapsed.
func (s *Service) openMedia(ctx context.Context, src mediaSource, rangeHeader string) (*MediaStream, bool, error) {
	target, err := url.Parse(src.URL)
	if err != nil || !s.allowMedia(target) {
		s.logger.WarnContext(ctx, "hf proxy blocked media URL", "host", hostOf(target))
		return nil, false, &Error{Status: http.StatusBadGateway, Code: "media_blocked", Message: "The media asset is not hosted on an allowed Hugging Face host."}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, false, &Error{Status: http.StatusBadGateway, Code: "media_unavailable", Message: "The media asset could not be fetched.", Err: err}
	}
	req.Header.Set("User-Agent", mediaUserAgent)
	if rangeHeader = strings.TrimSpace(rangeHeader); rangeHeader != "" && len(rangeHeader) <= 100 && rangePattern.MatchString(rangeHeader) {
		req.Header.Set("Range", rangeHeader)
	}
	resp, err := s.mediaClient.Do(req)
	if err != nil {
		s.logger.WarnContext(ctx, "hf proxy media fetch failed", "error", err)
		return nil, false, &Error{Status: http.StatusBadGateway, Code: "media_unavailable", Message: "The media asset could not be fetched.", Err: err}
	}
	switch resp.StatusCode {
	case http.StatusOK, http.StatusPartialContent, http.StatusRequestedRangeNotSatisfiable:
	default:
		_ = resp.Body.Close()
		expired := resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone
		return nil, expired, &Error{
			Status:  http.StatusBadGateway,
			Code:    "media_unavailable",
			Message: fmt.Sprintf("The media asset could not be fetched (upstream status %d).", resp.StatusCode),
		}
	}
	return &MediaStream{
		Status:        resp.StatusCode,
		ContentType:   safeMediaType(resp.Header.Get("Content-Type"), src.ContentType),
		ContentLength: resp.Header.Get("Content-Length"),
		ContentRange:  resp.Header.Get("Content-Range"),
		AcceptRanges:  resp.Header.Get("Accept-Ranges"),
		ETag:          resp.Header.Get("ETag"),
		LastModified:  resp.Header.Get("Last-Modified"),
		Body:          resp.Body,
	}, false, nil
}

func hostOf(u *url.URL) string {
	if u == nil {
		return ""
	}
	return u.Host
}

// safeMediaType only passes through audio, image (except SVG, which can carry
// scripts), and video types; anything else is served as opaque bytes.
func safeMediaType(upstream, declared string) string {
	for _, candidate := range []string{upstream, declared} {
		value := strings.ToLower(strings.TrimSpace(strings.SplitN(candidate, ";", 2)[0]))
		if value == "image/svg+xml" {
			continue
		}
		if strings.HasPrefix(value, "audio/") || strings.HasPrefix(value, "image/") || strings.HasPrefix(value, "video/") {
			return value
		}
	}
	return "application/octet-stream"
}

var unsafeFilenameChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func mediaFilename(dataset, split string, rowIdx int64, column, src string) string {
	ext := ""
	if parsed, err := url.Parse(src); err == nil {
		base := parsed.Path[strings.LastIndex(parsed.Path, "/")+1:]
		if dot := strings.LastIndex(base, "."); dot >= 0 && len(base)-dot <= 6 {
			ext = base[dot:]
		}
	}
	name := fmt.Sprintf("%s-%s-%d-%s", dataset, split, rowIdx, column)
	return unsafeFilenameChars.ReplaceAllString(name, "_") + unsafeFilenameChars.ReplaceAllString(ext, "")
}
