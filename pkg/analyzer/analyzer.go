package analyzer

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/mod/semver"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/yoichiwo7/k8sdepr/pkg/version"
)

const Doc = `find kubernetes api deprecation/removal in target version.
-targetVersion must be set to run the check.`

// apiPackagePrefixes are the import path prefixes of packages that define the APIs served by
// kube-apiserver itself: built-in resources, CustomResourceDefinition and APIService.
// Types of CRDs that other projects define are out of scope.
var apiPackagePrefixes = []string{
	"k8s.io/api/",
	"k8s.io/apiextensions-apiserver/pkg/apis/", // CustomResourceDefinition
	"k8s.io/kube-aggregator/pkg/apis/",         // APIService
}

var Analyzer = &analysis.Analyzer{
	Name:             "k8sdepr",
	Doc:              Doc,
	Run:              run,
	RunDespiteErrors: true,
	Requires:         []*analysis.Analyzer{inspect.Analyzer},
}

var targetVersion string   // -targetVersion flag
var ignoreDeprecation bool // -ignoreDeprecation flag
var ignoreRemoval bool     // -ignoreRemoval flag

func init() {
	// NOTE: If you want to pass parameter from 'go vet -vettool=...' you need to use flag module
	Analyzer.Flags.StringVar(&targetVersion, "targetVersion", targetVersion, "target semantic version of the Kubernetes (ex. v1.16.0)")
	Analyzer.Flags.BoolVar(&ignoreDeprecation, "ignoreDeprecation", ignoreDeprecation, "ignore deprecation detection")
	Analyzer.Flags.BoolVar(&ignoreRemoval, "ignoreRemoval", ignoreRemoval, "ignore removal detection")
}

func run(pass *analysis.Pass) (any, error) {
	if !semver.IsValid(targetVersion) {
		return nil, fmt.Errorf("invalid semver: %v", targetVersion)
	}

	deprecationMap := version.GetDeprecationMap()
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	insp.Preorder([]ast.Node{(*ast.Ident)(nil)}, func(n ast.Node) {
		ident := n.(*ast.Ident)
		typeName, ok := pass.TypesInfo.Uses[ident].(*types.TypeName)
		if !ok {
			return
		}
		apiVersion, ok := apiVersionOf(typeName.Pkg())
		if !ok {
			return
		}
		kind := typeName.Name()
		deprInfo, ok := deprecationMap[version.DeprecationKey{APIVersion: apiVersion, Kind: kind}]
		if !ok {
			return
		}

		if !ignoreRemoval && deprInfo.RemovedIn != "" && semver.Compare(targetVersion, deprInfo.RemovedIn) >= 0 {
			pass.Reportf(ident.Pos(), "%s", message(apiVersion, kind, "removed", deprInfo))
			return
		}
		if !ignoreDeprecation && deprInfo.DeprecatedIn != "" && semver.Compare(targetVersion, deprInfo.DeprecatedIn) >= 0 {
			pass.Reportf(ident.Pos(), "%s", message(apiVersion, kind, "deprecated", deprInfo))
		}
	})

	return nil, nil
}

// message builds a finding such as "extensions/v1beta1:Ingress is removed. Migrate to
// networking.k8s.io/v1beta1:Ingress. {deprecated=v1.14.0, removed=v1.22.0}".
// The migration sentence is left out when the data has no replacement API.
func message(apiVersion, kind, state string, info version.DeprecationInfo) string {
	migrate := ""
	if info.ReplacementAPI != "" {
		migrate = fmt.Sprintf(" Migrate to %v:%v.", info.ReplacementAPI, kind)
	}
	return fmt.Sprintf("%v:%v is %v.%v {deprecated=%v, removed=%v}",
		apiVersion, kind, state, migrate, info.DeprecatedIn, info.RemovedIn)
}

// apiVersionOf returns the apiVersion (such as "apps/v1" or "v1" for the core group) of a
// Kubernetes API package. The group comes from the package's GroupName constant and the
// version from its package name.
func apiVersionOf(pkg *types.Package) (string, bool) {
	if pkg == nil || !hasAPIPackagePrefix(pkg.Path()) {
		return "", false
	}
	groupName, ok := pkg.Scope().Lookup("GroupName").(*types.Const)
	if !ok || groupName.Val().Kind() != constant.String {
		return "", false
	}
	group := constant.StringVal(groupName.Val())
	if group == "" {
		return pkg.Name(), true
	}
	return group + "/" + pkg.Name(), true
}

func hasAPIPackagePrefix(path string) bool {
	for _, prefix := range apiPackagePrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
