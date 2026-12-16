package get_recent_map_history_handler

import (
	"compress/gzip"
	"fmt"
	"io"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	planetv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1"
	"github.com/raphoester/clickplanet.lol-backend/generated/proto/planet/v1/planetv1connect"
)

type Cache interface {
	Encoded(history *planetv1.MapHistory) ([]byte, bool)
	Compressed(raw []byte) ([]byte, bool)
}

func Compression(cache Cache) connect.HandlerOption {
	return connect.WithConditionalHandlerOptions(func(spec connect.Spec) []connect.HandlerOption {
		if spec.Procedure != planetv1connect.ClickServiceGetRecentMapHistoryProcedure {
			return nil
		}
		return []connect.HandlerOption{
			connect.WithCodec(binaryCodec{cache: cache}),
			connect.WithCompression("gzip",
				func() connect.Decompressor { return &gzip.Reader{} },
				func() connect.Compressor { return &compressor{cache: cache} },
			),
		}
	})
}

type binaryCodec struct{ cache Cache }

func (binaryCodec) Name() string { return "proto" }

func (c binaryCodec) Marshal(value any) ([]byte, error) {
	return c.MarshalAppend([]byte{}, value)
}

func (c binaryCodec) MarshalAppend(dst []byte, value any) ([]byte, error) {
	if response, ok := value.(*planetv1.GetRecentMapHistoryResponse); ok {
		if raw, hit := c.cache.Encoded(response.GetHistory()); hit {
			// Connect reuses the buffer it receives.
			return append(dst, raw...), nil
		}
	}
	msg, ok := value.(proto.Message)
	if !ok {
		return nil, fmt.Errorf("cannot encode %T as protobuf", value)
	}
	data, err := (proto.MarshalOptions{}).MarshalAppend(dst, msg)
	if err != nil {
		return nil, fmt.Errorf("failed to encode the reply: %w", err)
	}
	return data, nil
}

func (binaryCodec) Unmarshal(data []byte, value any) error {
	msg, ok := value.(proto.Message)
	if !ok {
		return fmt.Errorf("cannot decode protobuf into %T", value)
	}
	if err := proto.Unmarshal(data, msg); err != nil {
		return fmt.Errorf("failed to decode the request: %w", err)
	}
	return nil
}

type compressor struct {
	cache  Cache
	dst    io.Writer
	writer *gzip.Writer
	hit    bool
}

func (c *compressor) Reset(dst io.Writer) {
	c.dst, c.writer, c.hit = dst, nil, false
}

func (c *compressor) Write(raw []byte) (int, error) {
	if c.writer == nil {
		if zipped, ok := c.cache.Compressed(raw); ok {
			if _, err := c.dst.Write(zipped); err != nil {
				return 0, fmt.Errorf("failed to write the compressed history: %w", err)
			}
			c.hit = true
			return len(raw), nil
		}
		c.writer = gzip.NewWriter(c.dst)
	}
	n, err := c.writer.Write(raw)
	if err != nil {
		return n, fmt.Errorf("failed to compress the reply: %w", err)
	}
	return n, nil
}

func (c *compressor) Close() error {
	if c.writer == nil {
		if c.hit {
			return nil
		}
		c.writer = gzip.NewWriter(c.dst)
	}
	return c.writer.Close()
}
