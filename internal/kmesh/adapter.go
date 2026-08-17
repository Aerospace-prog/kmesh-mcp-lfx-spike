package kmesh

import "context"

type Adapter interface {
    GetVersion(context.Context, string) (Version, error)
    GetDaemonHealth(context.Context, string) (Health, error)
    ListDaemonPods(context.Context, string) ([]Pod, error)
}

type Version struct {
    PodName string `json:"pod_name"`
    Version string `json:"version"`
}

type Health struct {
    PodName string `json:"pod_name"`
    Ready bool `json:"ready"`
    Detail string `json:"detail,omitempty"`
}

type Pod struct {
    Name string `json:"name"`
    Namespace string `json:"namespace"`
    Ready bool `json:"ready"`
}
