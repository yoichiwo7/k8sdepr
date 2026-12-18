package imports

import (
	. "k8s.io/api/extensions/v1beta1"
	rbac "k8s.io/api/rbac/v1alpha1"
)

var (
	_ Ingress          // want `extensions/v1beta1:Ingress is removed. Migrate to networking.k8s.io/v1beta1:Ingress. {deprecated=v1.14.0, removed=v1.22.0}`
	_ rbac.ClusterRole // want `rbac.authorization.k8s.io/v1alpha1:ClusterRole is removed. Migrate to rbac.authorization.k8s.io/v1:ClusterRole. {deprecated=v1.17.0, removed=v1.20.0}`
)
