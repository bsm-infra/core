package service

import (
	"context"
	"strings"
	"time"

	"github.com/bsm-infra/core/printer"
	"github.com/bsm-infra/core/vars"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// ServiceRegister 创建租约注册服务
type ServiceRegister struct {
	cli     *clientv3.Client //etcd client
	leaseID clientv3.LeaseID //租约ID
	//租约keepalieve相应chan
	keepAliveChan <-chan *clientv3.LeaseKeepAliveResponse
	key           string //key
	val           string //value
}

// NewRegister 注册服务至路由表.
//
// ec:EtcdConfig;
//
// routeKey: ServiceRouteRootPrefix + ServiceKey + "/" + utils.GetLocationIP() + addr;
//
// gs:grpc.Server;
func RegisterService(cli *clientv3.Client, routeKey string, methods []string, lease int64) (*ServiceRegister, error) {

	ser := &ServiceRegister{
		cli: cli,
		key: routeKey,
		val: strings.Join(methods, ","),
	}

	//申请租约设置时间keepalive
	if err := ser.putKeyWithLease(lease); err != nil {
		return nil, err
	}

	return ser, nil
}

// 设置租约
func (s *ServiceRegister) putKeyWithLease(lease int64) error {
	//设置租约时间
	resp, err := s.cli.Grant(context.Background(), lease)
	if err != nil {
		return err
	}
	//注册服务并绑定租约
	_, err = s.cli.Put(context.Background(), s.key, s.val, clientv3.WithLease(resp.ID))
	if err != nil {
		return err
	}
	//设置续租 定期发送需求请求
	leaseRespChan, err := s.cli.KeepAlive(context.Background(), resp.ID)

	if err != nil {
		return err
	}
	s.leaseID = resp.ID
	s.keepAliveChan = leaseRespChan
	return nil
}

// ListenLeaseRespChan 监听 续租情况
func (s *ServiceRegister) ListenLeaseRespChan() {
	for {
		select {
		case leaseKeepResp := <-s.keepAliveChan:
			if leaseKeepResp == nil {
				//log.Println("close lease.")
				return
			} else {
				goto END
			}
		}
	END:
		time.Sleep(500 * time.Millisecond)
	}
}

// Close 注销服务
func (s *ServiceRegister) Close() error {
	//撤销租约
	if _, err := s.cli.Revoke(context.Background(), s.leaseID); err != nil {
		return err
	}
	return s.cli.Close()
}

func (s *ServiceRegister) SetAnonymous(key string, urls []string) {
	// remove reppeat, clear service all anonymous uri.
	anonymous, err := s.cli.Get(context.Background(), key)
	if err != nil {
		printer.Error("[BSM Register] Get Anonymous Fail: %v", err)
		return
	}

	var as []string
	if len(anonymous.Kvs) > 0 {
		val := string(anonymous.Kvs[0].Value)
		as = strings.Split(val, ",")
	}

	as = append(clearService(as), urls...)
	as = cleanAnonymous(as)
	newAnonymous := strings.Join(as, ",")

	// put anonymous to etcd
	_, err = s.cli.Put(context.Background(), key, newAnonymous)

	if err != nil {
		printer.Error("[BSM Register] Anonymous Fail.")
	} else {
		printer.Info("[BSM Register] Anonymous: %s", newAnonymous)
	}

}

// clearService 移除属于当前服务的匿名条目，保留其它服务条目（含长度较短的条目）。
func clearService(as []string) (out []string) {
	for _, v := range as {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if v == vars.ServiceKey ||
			strings.HasPrefix(v, vars.ServiceKey+"/") ||
			strings.HasPrefix(v, vars.ServiceKey+":") {
			continue
		}
		out = append(out, v)
	}
	return
}

// cleanAnonymous 去空、去重并保持顺序。
func cleanAnonymous(as []string) (out []string) {
	seen := make(map[string]struct{}, len(as))
	for _, v := range as {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return
}
