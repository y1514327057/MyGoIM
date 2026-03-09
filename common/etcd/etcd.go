package etcd

import (
	"context"
	"fmt"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// 维护etcd客户端和租约
type ServiceRegister struct {
	Client  *clientv3.Client
	LeaseId clientv3.LeaseID
}

func NewServiceRegister(endpoints []string, key, value string, ttl int64) (*ServiceRegister, error) {
	//创建etcd的客户端
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second, //超时时间
	})
	if err != nil {
		return nil, err
	}
	//New Lease
	lease := clientv3.NewLease(cli)
	grant, err := lease.Grant(context.TODO(), ttl)
	if err != nil {
		return nil, err
	}
	//绑定键值到租约
	_, err = cli.Put(context.TODO(), key, value, clientv3.WithLease(grant.ID))
	if err != nil {
		return nil, err
	}
	//启动心跳续约
	keepAlive, err := lease.KeepAlive(context.TODO(), grant.ID)
	if err != nil {
		return nil, err
	}
	go func() {
		for ka := range keepAlive {
			//自动发送一个心跳来,通过检测心跳来确定是否是正常工作的
			fmt.Printf("心跳续约中: 租约ID %d, 响应: %v\n", grant.ID, ka.TTL)
		}
	}()
	return &ServiceRegister{
		Client:  cli,
		LeaseId: grant.ID,
	}, nil
}
func (s *ServiceRegister) Close() {
	s.Client.Lease.Revoke(context.TODO(), s.LeaseId)
	s.Client.Close()
}
