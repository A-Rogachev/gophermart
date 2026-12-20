package middleware

import (
	"compress/gzip"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	ports "github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/gin-gonic/gin"
)

type compressWriter struct {
	gin.ResponseWriter
	zw          *gzip.Writer
	wroteHeader bool
	compress    bool
}

func newCompressWriter(w gin.ResponseWriter) *compressWriter {
	return &compressWriter{ResponseWriter: w}
}

func (c *compressWriter) Header() http.Header {
	return c.ResponseWriter.Header()
}

func (c *compressWriter) Unwrap() http.ResponseWriter {
	return c.ResponseWriter
}

func (c *compressWriter) WriteHeader(statusCode int) {
	if c.wroteHeader {
		return
	}
	c.wroteHeader = true
	contentType := c.Header().Get("Content-Type")
	if contentType == "" {
		c.ResponseWriter.WriteHeader(statusCode)
		return
	}

	c.compress = statusCode >=
		http.StatusOK && statusCode < http.StatusMultipleChoices && isCompressible(contentType)
	if c.compress {
		c.Header().Set("Content-Encoding", "gzip")
		c.Header().Add("Vary", "Accept-Encoding")
		c.Header().Del("Content-Length")
		c.zw = gzip.NewWriter(c.ResponseWriter)
	}
	c.ResponseWriter.WriteHeader(statusCode)
}

func (c *compressWriter) Write(data []byte) (int, error) {
	if !c.wroteHeader {
		if c.Header().Get("Content-Type") == "" {
			c.Header().Set("Content-Type", http.DetectContentType(data))
		}
		c.WriteHeader(http.StatusOK)
	}
	if c.compress {
		return c.zw.Write(data)
	}
	return c.ResponseWriter.Write(data)
}

func (c *compressWriter) Close() error {
	if c.zw == nil {
		return nil
	}
	return c.zw.Close()
}

func (c compressReader) Read(p []byte) (n int, err error) {
	return c.zr.Read(p)
}

type compressReader struct {
	r  io.ReadCloser
	zr *gzip.Reader
}

func (c *compressReader) Close() error {
	if err := c.r.Close(); err != nil {
		return err
	}
	return c.zr.Close()
}

func isCompressible(contentType string) bool {
	if contentType == "" {
		return false
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	return mediaType == "application/json" ||
		mediaType == "text/plain" ||
		mediaType == "text/html"
}

func newCompressReader(r io.ReadCloser) (*compressReader, error) {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	return &compressReader{
		r:  r,
		zr: zr,
	}, nil
}

func GzipMiddleware(logger ports.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		gzipOn := false
		request := c.Request
		if strings.Contains(request.Header.Get("Content-Encoding"), "gzip") {
			gzipOn = true
			compReader, err := newCompressReader(request.Body)
			if err != nil {
				logger.Error(fmt.Sprintf("gzip request error: %s", err))
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid gzip request body"})
				return
			}
			request.Body = compReader
			request.Header.Del("Content-Encoding")
			defer compReader.Close()
		}

		if !gzipOn {
			c.Next()
			return
		}

		ow := c.Writer
		cw := newCompressWriter(ow)
		c.Writer = cw

		c.Next()

		cw.Close()
		c.Writer = ow

	}
}
