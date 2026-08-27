package nacos

import (
	"fmt"
	"sync"

	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/v2/model"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/zeromicro/go-zero/core/logx"
)

// ServiceDiscovery 服务发现管理器（供网关使用）
type ServiceDiscovery struct {
	client naming_client.INamingClient
	group  string

	mu    sync.RWMutex
	cache map[string][]model.Instance
}

// NewServiceDiscovery 创建服务发现管理器
func NewServiceDiscovery(client naming_client.INamingClient, group string) *ServiceDiscovery {
	if group == "" {
		group = "DEFAULT_GROUP"
	}
	return &ServiceDiscovery{
		client: client,
		group:  group,
		cache:  make(map[string][]model.Instance),
	}
}

// Subscribe 订阅服务变化
func (sd *ServiceDiscovery) Subscribe(serviceNames []string) error {
	for _, name := range serviceNames {
		// 先拉取一次全量实例
		instances, err := sd.client.SelectAllInstances(vo.SelectAllInstancesParam{
			ServiceName: name,
			GroupName:   sd.group,
		})
		if err != nil {
			logx.Errorf("首次拉取服务 %s 实例失败: %v", name, err)
			continue
		}
		sd.mu.Lock()
		sd.cache[name] = filterHealthy(instances)
		sd.mu.Unlock()
		logx.Infof("服务 %s 初始实例数: %d (健康: %d)", name, len(instances), len(filterHealthy(instances)))

		// 订阅后续变化
		err = sd.client.Subscribe(&vo.SubscribeParam{
			ServiceName: name,
			GroupName:   sd.group,
			SubscribeCallback: func(services []model.Instance, err error) {
				if err != nil {
					logx.Errorf("服务 %s 订阅回调错误: %v", name, err)
					return
				}
				healthy := filterHealthy(services)
				sd.mu.Lock()
				sd.cache[name] = healthy
				sd.mu.Unlock()
				logx.Infof("服务 %s 实例更新, 健康实例数: %d", name, len(healthy))
			},
		})
		if err != nil {
			return fmt.Errorf("订阅服务 %s 失败: %w", name, err)
		}
	}
	return nil
}

// GetOneInstance 获取一个健康实例（Nacos 内置负载均衡）
func (sd *ServiceDiscovery) GetOneInstance(serviceName string) (*model.Instance, error) {
	instance, err := sd.client.SelectOneHealthyInstance(vo.SelectOneHealthInstanceParam{
		ServiceName: serviceName,
		GroupName:   sd.group,
	})
	if err != nil {
		return nil, err
	}
	return instance, nil
}

// GetInstances 获取某服务的所有健康实例
func (sd *ServiceDiscovery) GetInstances(serviceName string) []model.Instance {
	sd.mu.RLock()
	defer sd.mu.RUnlock()
	return sd.cache[serviceName]
}

func filterHealthy(instances []model.Instance) []model.Instance {
	var healthy []model.Instance
	for _, inst := range instances {
		if inst.Healthy && inst.Enable {
			healthy = append(healthy, inst)
		}
	}
	return healthy
}
