/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	PENDING_STATE  = "PENDING"
	CREATED_STATE  = "CREATED"
	CREATING_STATE = "CREATING"
	ERROR_STATE    = "ERROR"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// TSS3BucketSpec defines the desired state of TSS3Bucket
type TSS3BucketSpec struct {
	// BucketName is name of the s3object to create a store name
	BucketName string `json:"bucketName"`
	SecretRef  string `json:"secretRef"`
	Region     string `json:"region,omitempty"`
	Endpoint   string `json:"endpoint,omitempty"`
	Versioning bool   `json:"versioning,omitempty"`
	// ForceDelete force delete
	ForceDelete bool `json:"forceDelete,omitempty"`
	// Locked prevents deletion of binary from objects from the s3object
	Locked bool `json:"locked,omitempty"`
}

// TSS3BucketStatus defines the observed state of TSS3Bucket.
type TSS3BucketStatus struct {
	Phase      string             `json:"phase,omitempty"`
	Message    string             `json:"message,omitempty"`
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="State",type=string,JSONPath=`.status.state`

// TSS3Bucket is the Schema for the tss3buckets API
type TSS3Bucket struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of TSS3Bucket
	// +required
	Spec TSS3BucketSpec `json:"spec"`

	// status defines the observed state of TSS3Bucket
	// +optional
	Status TSS3BucketStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// TSS3BucketList contains a list of TSS3Bucket
type TSS3BucketList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []TSS3Bucket `json:"items"`
}

func init() {
	SchemeBuilder.Register(&TSS3Bucket{}, &TSS3BucketList{})
}
