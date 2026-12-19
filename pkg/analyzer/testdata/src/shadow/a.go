package shadow

import (
	ext "k8s.io/api/extensions/v1beta1"
)

type local struct {
	Ingress ext.DaemonSet // want `extensions/v1beta1:DaemonSet is removed. Migrate to apps/v1:DaemonSet. {deprecated=v1.9.0, removed=v1.16.0}`
}

func f() {
	ext := local{}
	_ = ext.Ingress // a field of the local variable, not the Ingress type
}
