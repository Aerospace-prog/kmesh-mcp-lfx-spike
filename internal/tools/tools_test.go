package tools

import (
    "context"
    "testing"
    "kmesh-mcp-spike/internal/kmesh"
)

func TestReadOnlyTools(t *testing.T) {
    srv := Server{Kmesh: kmesh.MockAdapter{
        Version: kmesh.Version{PodName:"kmesh-a", Version:"v1.2.0"},
        Health: kmesh.Health{PodName:"kmesh-a", Ready:true},
        Pods: []kmesh.Pod{
            {Name:"kmesh-a", Namespace:"kmesh-system", Ready:true},
            {Name:"kmesh-b", Namespace:"other", Ready:false},
        },
    }}
    v, err := srv.GetVersion(context.Background(), "")
    if err != nil || v.Version == "" { t.Fatalf("version: %+v %v", v, err) }
    h, err := srv.GetDaemonHealth(context.Background(), "kmesh-a")
    if err != nil || !h.Ready { t.Fatalf("health: %+v %v", h, err) }
    pods, err := srv.ListDaemonPods(context.Background(), "kmesh-system")
    if err != nil || len(pods) != 1 { t.Fatalf("pods: %+v %v", pods, err) }
}
