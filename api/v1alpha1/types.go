// Package v1alpha1 contains the ManagedConfig API types.
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

var (
	// GroupVersion identifies the API group and version for ManagedConfig.
	GroupVersion = schema.GroupVersion{Group: "platform.ravikant-sharma781.github.io", Version: "v1alpha1"}

	// SchemeBuilder registers the types with a runtime scheme.
	SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion}

	// AddToScheme adds the types in this group-version to the given scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)

// ManagedConfigSpec defines the desired state: the key/value data that must
// exist as a ConfigMap, and optionally a Deployment that should be restarted
// whenever that data changes.
type ManagedConfigSpec struct {
	// Data is the configuration the operator keeps in sync. The reconciler
	// owns the resulting ConfigMap: manual edits to it are reverted on the
	// next reconcile (drift correction).
	Data map[string]string `json:"data"`

	// TargetDeployment, if set, names a Deployment in the same namespace
	// whose pod template is annotated with the config hash on every change,
	// which triggers a rolling restart so pods pick up the new values.
	TargetDeployment string `json:"targetDeployment,omitempty"`
}

// ManagedConfigStatus is the observed state written back by the reconciler.
type ManagedConfigStatus struct {
	// ObservedGeneration is the .metadata.generation last acted on.
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// ConfigMapName is the name of the ConfigMap the operator manages.
	ConfigMapName string `json:"configMapName,omitempty"`

	// ConfigHash is the hash of the currently applied data.
	ConfigHash string `json:"configHash,omitempty"`

	// Synced reports whether the last reconcile completed without error.
	Synced bool `json:"synced"`

	// LastSyncTime is when the ConfigMap was last written.
	LastSyncTime *metav1.Time `json:"lastSyncTime,omitempty"`
}

// ManagedConfig is the Schema for the managedconfigs API.
type ManagedConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ManagedConfigSpec   `json:"spec,omitempty"`
	Status ManagedConfigStatus `json:"status,omitempty"`
}

// ManagedConfigList contains a list of ManagedConfig.
type ManagedConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ManagedConfig `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ManagedConfig{}, &ManagedConfigList{})
}

// DeepCopyInto copies the receiver into out.
func (in *ManagedConfigSpec) DeepCopyInto(out *ManagedConfigSpec) {
	*out = *in
	if in.Data != nil {
		out.Data = make(map[string]string, len(in.Data))
		for k, v := range in.Data {
			out.Data[k] = v
		}
	}
}

// DeepCopy returns a deep copy of the spec.
func (in *ManagedConfigSpec) DeepCopy() *ManagedConfigSpec {
	if in == nil {
		return nil
	}
	out := new(ManagedConfigSpec)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into out.
func (in *ManagedConfigStatus) DeepCopyInto(out *ManagedConfigStatus) {
	*out = *in
	if in.LastSyncTime != nil {
		t := in.LastSyncTime.DeepCopy()
		out.LastSyncTime = t
	}
}

// DeepCopy returns a deep copy of the status.
func (in *ManagedConfigStatus) DeepCopy() *ManagedConfigStatus {
	if in == nil {
		return nil
	}
	out := new(ManagedConfigStatus)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyInto copies the receiver into out.
func (in *ManagedConfig) DeepCopyInto(out *ManagedConfig) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	in.Spec.DeepCopyInto(&out.Spec)
	in.Status.DeepCopyInto(&out.Status)
}

// DeepCopy returns a deep copy of the object.
func (in *ManagedConfig) DeepCopy() *ManagedConfig {
	if in == nil {
		return nil
	}
	out := new(ManagedConfig)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyObject implements runtime.Object.
func (in *ManagedConfig) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}

// DeepCopyInto copies the receiver into out.
func (in *ManagedConfigList) DeepCopyInto(out *ManagedConfigList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ListMeta.DeepCopyInto(&out.ListMeta)
	if in.Items != nil {
		out.Items = make([]ManagedConfig, len(in.Items))
		for i := range in.Items {
			in.Items[i].DeepCopyInto(&out.Items[i])
		}
	}
}

// DeepCopy returns a deep copy of the list.
func (in *ManagedConfigList) DeepCopy() *ManagedConfigList {
	if in == nil {
		return nil
	}
	out := new(ManagedConfigList)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyObject implements runtime.Object.
func (in *ManagedConfigList) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}
