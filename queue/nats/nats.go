package nats

import (
	"errors"
	"strings"

	"github.com/bsm-infra/core/errcode"
	"github.com/bsm-infra/core/vars"
	natsgo "github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// defaultStreamMaxBytes 流默认最大存储字节数（1 GiB）。
const defaultStreamMaxBytes int64 = 1 << 30

type Nats struct {
	Client natsgo.JetStreamContext
	conn   *natsgo.Conn
}

// Close 关闭底层 NATS 连接。
func (mq *Nats) Close() {
	if mq != nil && mq.conn != nil {
		_ = mq.conn.Drain()
	}
}

func NewNats(endpoints []string, space string) (*Nats, error) {
	if len(endpoints) == 0 {
		return nil, errcode.ErrMq
	}
	if space == "" {
		space = vars.MQSpaceName
	}
	jetStream, conn, err := connect(endpoints, space)
	if err != nil {
		return nil, err
	}

	return &Nats{
		Client: jetStream,
		conn:   conn,
	}, nil
}

// NatsNew 创建 JetStream 上下文（保持向后兼容；底层连接生命周期由返回的上下文持有，
// 如需显式关闭请使用 NewNats + Close）。
func NatsNew(endpoints []string, space string) (natsgo.JetStreamContext, error) {
	if len(endpoints) == 0 {
		return nil, errcode.ErrMq
	}
	if space == "" {
		space = vars.MQSpaceName
	}
	js, _, err := connect(endpoints, space)
	return js, err
}

// connect 建立连接并初始化/更新 JetStream 流，返回上下文与连接句柄。
// 注意：不能在函数内关闭连接，否则返回的 JetStreamContext 会立即失效。
func connect(endpoints []string, space string) (natsgo.JetStreamContext, *natsgo.Conn, error) {
	var serverUrl string
	if len(endpoints) > 1 {
		serverUrl = strings.Join(endpoints, ",")
	} else {
		serverUrl = endpoints[0]
	}

	conn, err := natsgo.Connect(serverUrl, natsgo.DontRandomize())
	if err != nil {
		return nil, nil, err
	}

	js, err := conn.JetStream(natsgo.PublishAsyncMaxPending(256))
	if err != nil {
		conn.Close()
		return nil, nil, err
	}

	streamCfg := &natsgo.StreamConfig{
		Name:      space,
		Subjects:  []string{space}, //jetstream不支持通配符
		Retention: natsgo.WorkQueuePolicy,
		MaxBytes:  defaultStreamMaxBytes,
	}
	if _, err := js.AddStream(streamCfg); err != nil {
		if errors.Is(err, jetstream.ErrStreamNameAlreadyInUse) {
			// 已存在的流同步为当前配置（修复历史 MaxBytes=8 等错误配置）
			if _, uerr := js.UpdateStream(streamCfg); uerr != nil {
				conn.Close()
				return nil, nil, uerr
			}
		} else {
			conn.Close()
			return nil, nil, err
		}
	}

	return js, conn, nil
}

func (mq *Nats) Subscribe(topic string, do func([]byte)) (err error) {
	_, err = mq.Client.Subscribe(topic, func(m *natsgo.Msg) {
		do(m.Data)
		_ = m.Ack()
	})
	return
}

func (mq *Nats) Producer(topic string, data []byte) (err error) {
	_, err = mq.Client.Publish(topic, data)
	return
}
