package auditlog

import (
	"context"

	"go.laravel.com/web"
)

type requestMetadata struct {
	remoteIP  *string
	userAgent *string
}

type requestMetadataKey struct{}

// CaptureRequestMetadata adds the configured request values to the request context.
type CaptureRequestMetadata struct {
	remoteIP  bool
	userAgent bool
}

// Handle captures the client IP and user agent enabled by the application.
func (m CaptureRequestMetadata) Handle(r *web.Request, next web.Next) *web.Response {
	var values requestMetadata
	if m.remoteIP {
		values.remoteIP = new(r.IP())
	}
	if m.userAgent {
		if agents := r.Header.Values("User-Agent"); len(agents) > 0 {
			values.userAgent = new(agents[0])
		}
	}
	ctx := context.WithValue(r.Context(), requestMetadataKey{}, values)
	return next(r.WithContext(ctx))
}

func (log LogData) requestMetadata(ctx context.Context) requestMetadata {
	if log.WithoutRequestMetadata {
		return requestMetadata{}
	}
	values, _ := ctx.Value(requestMetadataKey{}).(requestMetadata)
	if log.RemoteIP != nil {
		values.remoteIP = log.RemoteIP
	}
	if log.UserAgent != nil {
		values.userAgent = log.UserAgent
	}
	return values
}
