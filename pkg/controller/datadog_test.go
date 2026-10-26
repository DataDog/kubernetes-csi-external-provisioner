package controller

import (
	"context"
	"reflect"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	v1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"
	"sigs.k8s.io/sig-storage-lib-external-provisioner/v13/controller"
)

func TestProvisionWithAnnotationMutableParameters(t *testing.T) {
	requestedBytes, _ := provisionTestcases()
	deletePolicy := v1.PersistentVolumeReclaimDelete
	tc := provisioningTestcase{
		pluginCapabilities: provisionWithVACCapabilities,
		expectCreateVolDo: func(t *testing.T, ctx context.Context, req *csi.CreateVolumeRequest) {
			if !reflect.DeepEqual(req.MutableParameters, map[string]string{"iops": "10000"}) {
				t.Errorf("Missing or incorrect mutable parameters: %v", req.MutableParameters)
			}
		},
		volOpts: controller.ProvisionOptions{
			StorageClass: &storagev1.StorageClass{
				ReclaimPolicy: &deletePolicy,
				Parameters: map[string]string{
					"fstype":     "ext3",
					"test-param": "from-sc",
				},
			},
			PVName: "test-name",
			PVC:    createFakeNamedPVC(requestedBytes, "fake-pvc", map[string]string{driverName + "/iops": "10000"}),
		},
		expectedPVSpec: &pvSpec{
			Name: "test-testi",
			Annotations: map[string]string{
				annDeletionProvisionerSecretRefName:      "",
				annDeletionProvisionerSecretRefNamespace: "",
				driverName + "/iops":                     "10000",
			},
			ReclaimPolicy: v1.PersistentVolumeReclaimDelete,
			Capacity: v1.ResourceList{
				v1.ResourceName(v1.ResourceStorage): bytesToQuantity(requestedBytes),
			},
			CSIPVS: &v1.CSIPersistentVolumeSource{
				Driver:       "test-driver",
				VolumeHandle: "test-volume-id",
				FSType:       "ext3",
				VolumeAttributes: map[string]string{
					"storage.kubernetes.io/csiProvisionerIdentity": "test-provisioner",
				},
			},
		},
		expectState: controller.ProvisioningFinished,
	}
	runProvisionTest(t, tc, requestedBytes, driverName, "" /* no migration */, true /* Provision() */)
}
