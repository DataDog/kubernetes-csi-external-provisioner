package controller

import (
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// annotationMutableParameters returns the claim annotations prefixed with "<driverName>/", keyed by
// the parameter name without that prefix. They are passed to the driver as CreateVolume mutable
// parameters, so a volume can get them at creation without a VolumeAttributesClass.
func annotationMutableParameters(annotations map[string]string, driverName string) map[string]string {
	parameters := make(map[string]string)
	for key, value := range annotations {
		if parameter, ok := strings.CutPrefix(key, driverName+"/"); ok {
			parameters[parameter] = value
		}
	}
	return parameters
}

// copyDriverAnnotations copies the claim annotations prefixed with "<driverName>/" to the PV.
// The volume modifier reads them on the PV to skip parameters already applied at creation.
func copyDriverAnnotations(pv *metav1.ObjectMeta, annotations map[string]string, driverName string) {
	for key, value := range annotations {
		if strings.HasPrefix(key, driverName+"/") {
			metav1.SetMetaDataAnnotation(pv, key, value)
		}
	}
}
