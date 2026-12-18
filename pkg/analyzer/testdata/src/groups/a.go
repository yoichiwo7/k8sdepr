package groups

import (
	rbacv1alpha1 "k8s.io/api/rbac/v1alpha1"
	schedulingv1beta1 "k8s.io/api/scheduling/v1beta1"
	storagev1beta1 "k8s.io/api/storage/v1beta1"
)

var (
	_ rbacv1alpha1.ClusterRole        // want `rbac.authorization.k8s.io/v1alpha1:ClusterRole is removed. Migrate to rbac.authorization.k8s.io/v1:ClusterRole. {deprecated=v1.17.0, removed=v1.20.0}`
	_ schedulingv1beta1.PriorityClass // want `scheduling.k8s.io/v1beta1:PriorityClass is removed. Migrate to scheduling.k8s.io/v1:PriorityClass. {deprecated=v1.14.0, removed=v1.17.0}`
	_ storagev1beta1.CSINode          // want `storage.k8s.io/v1beta1:CSINode is deprecated. Migrate to :CSINode. {deprecated=v1.17.0, removed=}`
)
