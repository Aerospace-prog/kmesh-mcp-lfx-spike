package kmesh

import "context"

type MockAdapter struct {
    Version Version
    Health Health
    Pods []Pod
}

func (m MockAdapter) GetVersion(ctx context.Context, pod string) (Version, error) {
    v := m.Version
    if pod != "" { v.PodName = pod }
    return v, nil
}

func (m MockAdapter) GetDaemonHealth(ctx context.Context, pod string) (Health, error) {
    h := m.Health
    if pod != "" { h.PodName = pod }
    return h, nil
}

func (m MockAdapter) ListDaemonPods(ctx context.Context, ns string) ([]Pod, error) {
    if ns == "" { return m.Pods, nil }
    out := []Pod{}
    for _, p := range m.Pods {
        if p.Namespace == ns { out = append(out, p) }
    }
    return out, nil
}
