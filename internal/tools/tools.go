package tools

import (
    "context"
    "fmt"
    "kmesh-mcp-spike/internal/kmesh"
)

type Server struct { Kmesh kmesh.Adapter }

func (s Server) GetVersion(ctx context.Context, pod string) (kmesh.Version, error) {
    return s.Kmesh.GetVersion(ctx, pod)
}

func (s Server) GetDaemonHealth(ctx context.Context, pod string) (kmesh.Health, error) {
    return s.Kmesh.GetDaemonHealth(ctx, pod)
}

func (s Server) ListDaemonPods(ctx context.Context, ns string) ([]kmesh.Pod, error) {
    pods, err := s.Kmesh.ListDaemonPods(ctx, ns)
    if err != nil { return nil, err }
    if pods == nil { return nil, fmt.Errorf("kmesh returned no pod list") }
    return pods, nil
}
