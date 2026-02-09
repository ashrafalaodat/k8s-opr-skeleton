package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// MyKindSpec describes the desired workload state managed by the operator.
type MyKindSpec struct {
	Image    string            `json:"image"`
	Replicas *int32            `json:"replicas,omitempty"`
	Env      map[string]string `json:"env,omitempty"`
}

// MyKindStatus captures observed state reported by the operator.
type MyKindStatus struct {
	AvailableReplicas int32              `json:"availableReplicas,omitempty"`
	Conditions        []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// MyKind represents the custom resource reconciled by the controller.
type MyKind struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   MyKindSpec   `json:"spec,omitempty"`
	Status MyKindStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// MyKindList contains a list of MyKind objects.
type MyKindList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []MyKind `json:"items"`
}

// DeepCopyInto copies the receiver into out. in must be non-nil.
func (in *MyKind) DeepCopyInto(out *MyKind) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	in.Spec.DeepCopyInto(&out.Spec)
	in.Status.DeepCopyInto(&out.Status)
}

// DeepCopy creates a deep copy of MyKind.
func (in *MyKind) DeepCopy() *MyKind {
	if in == nil {
		return nil
	}
	out := new(MyKind)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyObject returns a generically typed copy of MyKind.
func (in *MyKind) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}

// DeepCopyInto copies the receiver list into out.
func (in *MyKindList) DeepCopyInto(out *MyKindList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ListMeta.DeepCopyInto(&out.ListMeta)
	if in.Items != nil {
		out.Items = make([]MyKind, len(in.Items))
		for i := range in.Items {
			in.Items[i].DeepCopyInto(&out.Items[i])
		}
	}
}

// DeepCopy creates a deep copy of the list.
func (in *MyKindList) DeepCopy() *MyKindList {
	if in == nil {
		return nil
	}
	out := new(MyKindList)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyObject returns a generically typed copy of the list.
func (in *MyKindList) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}

// DeepCopyInto copies the spec.
func (in *MyKindSpec) DeepCopyInto(out *MyKindSpec) {
	*out = *in
	if in.Replicas != nil {
		replicas := new(int32)
		*replicas = *in.Replicas
		out.Replicas = replicas
	}
	if in.Env != nil {
		out.Env = make(map[string]string, len(in.Env))
		for k, v := range in.Env {
			out.Env[k] = v
		}
	}
}

// DeepCopyInto copies the status.
func (in *MyKindStatus) DeepCopyInto(out *MyKindStatus) {
	*out = *in
	if in.Conditions != nil {
		out.Conditions = make([]metav1.Condition, len(in.Conditions))
		for i := range in.Conditions {
			in.Conditions[i].DeepCopyInto(&out.Conditions[i])
		}
	}
}
