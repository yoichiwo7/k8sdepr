package crd

import (
	apiextensionsv1beta1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1beta1"
	apiregistrationv1beta1 "k8s.io/kube-aggregator/pkg/apis/apiregistration/v1beta1"
)

var (
	_ apiextensionsv1beta1.CustomResourceDefinition // want `apiextensions.k8s.io/v1beta1:CustomResourceDefinition is removed. Migrate to apiextensions.k8s.io/v1:CustomResourceDefinition. {deprecated=v1.16.0, removed=v1.19.0}`
	_ apiregistrationv1beta1.APIService             // want `apiregistration.k8s.io/v1beta1:APIService is removed. Migrate to apiregistration.k8s.io/v1:APIService. {deprecated=v1.19.0, removed=v1.22.0}`
)
