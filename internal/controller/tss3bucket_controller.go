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

package controller

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	infrav1 "github.com/dhananjayksharma/dkgosql-tss3-k8operator/api/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const bucketFinalizer = "infra.gomicroservicesrunner.in/finalizer"

// TSS3BucketReconciler reconciles a TSS3Bucket object
type TSS3BucketReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func newS3Client(ctx context.Context, c client.Client, bucket *infrav1.TSS3Bucket) (*s3.Client, error) {
	sec := &corev1.Secret{}
	if err := c.Get(ctx, types.NamespacedName{Name: bucket.Spec.SecretRef, Namespace: bucket.Namespace}, sec); err != nil {
		return nil, err
	}

	endpoint := string(sec.Data["endpoint"])
	accessKey := string(sec.Data["accessKey"])
	secretKey := string(sec.Data["secretKey"])
	region := string(sec.Data["region"])
	if bucket.Spec.Endpoint != "" {
		endpoint = bucket.Spec.Endpoint
	}
	if bucket.Spec.Region != "" {
		region = bucket.Spec.Region
	}

	endpoint, err := normalizeS3Endpoint(endpoint)
	if err != nil {
		return nil, err
	}

	resolver := aws.EndpointResolverWithOptionsFunc(func(service, reg string, _ ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL:               endpoint,
			HostnameImmutable: true,
		}, nil
	})

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
		config.WithEndpointResolverWithOptions(resolver),
	)
	if err != nil {
		return nil, err
	}

	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
	}), nil
}

func normalizeS3Endpoint(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("s3 endpoint is required")
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse s3 endpoint: %w", err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("s3 endpoint must include scheme and host: %q", raw)
	}

	host := parsed.Hostname()
	port := parsed.Port()

	// When the controller runs on the host, cluster-local DNS names are not resolvable.
	// Rewrite them to localhost so they work with a local port-forward.
	if !runningInCluster() && isClusterServiceHost(host) {
		host = "127.0.0.1"
		if port == "9001" {
			port = "9000"
		}
	}

	// MinIO serves the S3 API on 9000; 9001 is the console UI.
	if isMinIOHost(host) && port == "9001" {
		port = "9000"
	}

	parsed.Host = net.JoinHostPort(host, port)
	if port == "" {
		parsed.Host = host
	}

	return parsed.String(), nil
}

func runningInCluster() bool {
	return os.Getenv("KUBERNETES_SERVICE_HOST") != ""
}

func isClusterServiceHost(host string) bool {
	return strings.HasSuffix(host, ".svc") || strings.HasSuffix(host, ".svc.cluster.local")
}

func isMinIOHost(host string) bool {
	return strings.Contains(strings.ToLower(host), "minio")
}

// +kubebuilder:rbac:groups=infra.gomicroservicesrunner.in,resources=tss3buckets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=infra.gomicroservicesrunner.in,resources=tss3buckets/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=infra.gomicroservicesrunner.in,resources=tss3buckets/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the TSS3Bucket object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.23.1/pkg/reconcile
func (r *TSS3BucketReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	bucket := &infrav1.TSS3Bucket{}
	if err := r.Get(ctx, req.NamespacedName, bucket); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if bucket.ObjectMeta.DeletionTimestamp.IsZero() {
		if !controllerutil.ContainsFinalizer(bucket, bucketFinalizer) {
			controllerutil.AddFinalizer(bucket, bucketFinalizer)
			if err := r.Update(ctx, bucket); err != nil {
				return ctrl.Result{}, err
			}
		}

		if err := r.reconcileBucket(ctx, bucket); err != nil {
			r.setCondition(ctx, bucket, "Ready", metav1.ConditionFalse, "ReconcileFailed", err.Error())
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}

		r.setCondition(ctx, bucket, "Ready", metav1.ConditionTrue, "Reconciled", "Bucket is ready")
		return ctrl.Result{}, r.Status().Update(ctx, bucket)
	}

	if controllerutil.ContainsFinalizer(bucket, bucketFinalizer) {
		if err := r.deleteBucketIfAllowed(ctx, bucket); err != nil {
			return ctrl.Result{RequeueAfter: 30 * time.Second}, err
		}
		controllerutil.RemoveFinalizer(bucket, bucketFinalizer)
		return ctrl.Result{}, r.Update(ctx, bucket)
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *TSS3BucketReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&infrav1.TSS3Bucket{}).
		Named("tss3bucket").
		Complete(r)
}

func (r *TSS3BucketReconciler) reconcileBucket(ctx context.Context, cr *infrav1.TSS3Bucket) error {
	s3c, err := newS3Client(ctx, r.Client, cr)
	if err != nil {
		return err
	}

	_, err = s3c.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(cr.Spec.BucketName),
	})
	if err == nil {
		return nil
	}

	_, err = s3c.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(cr.Spec.BucketName),
	})
	log.Printf("Bucket name %s", cr.Spec.BucketName)
	return err
}

func (r *TSS3BucketReconciler) deleteBucketIfAllowed(ctx context.Context, cr *infrav1.TSS3Bucket) error {
	if cr.Spec.Locked {
		return fmt.Errorf("bucket is locked, refusing delete")
	}

	s3c, err := newS3Client(ctx, r.Client, cr)
	if err != nil {
		return err
	}

	if cr.Spec.ForceDelete {
		// list objects and delete them first
	}

	_, err = s3c.DeleteBucket(ctx, &s3.DeleteBucketInput{
		Bucket: aws.String(cr.Spec.BucketName),
	})
	return err
}

func (r *TSS3BucketReconciler) setCondition(
	ctx context.Context,
	bucket *infrav1.TSS3Bucket,
	condType string,
	status metav1.ConditionStatus,
	reason string,
	message string,
) {

	condition := metav1.Condition{
		Type:               condType,
		Status:             status,
		Reason:             reason,
		Message:            message,
		LastTransitionTime: metav1.Now(),
		ObservedGeneration: bucket.GetGeneration(),
	}

	meta.SetStatusCondition(&bucket.Status.Conditions, condition)
}
