// Package controller implements the ManagedConfig reconciler.
package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	platformv1alpha1 "github.com/ravikant-sharma781/config-sync-operator/api/v1alpha1"
)

const hashAnnotation = "platform.ravikant-sharma781.github.io/config-hash"

// ManagedConfigReconciler reconciles ManagedConfig objects into ConfigMaps
// and optionally rolls the target Deployment when the data changes.
type ManagedConfigReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// Reconcile drives the actual state toward the desired state declared in a
// ManagedConfig. It is level-based: it looks at the whole current state every
// time rather than reacting to individual events, so missed or duplicated
// events are harmless.
func (r *ManagedConfigReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// 1. Fetch the ManagedConfig. A NotFound here means it was deleted:
	// owned ConfigMaps are garbage-collected via the owner reference, so
	// there is nothing to clean up by hand and no finalizer is needed yet.
	var mc platformv1alpha1.ManagedConfig
	if err := r.Get(ctx, req.NamespacedName, &mc); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	hash := hashData(mc.Spec.Data)
	cmName := mc.Name + "-config"

	// 2. Create or update the ConfigMap. CreateOrUpdate fetches the current
	// object and only issues a write when the mutate function changed it,
	// which also reverts manual drift on the next reconcile.
	cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: cmName, Namespace: mc.Namespace}}
	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, cm, func() error {
		cm.Data = mc.Spec.Data
		if cm.Annotations == nil {
			cm.Annotations = map[string]string{}
		}
		cm.Annotations[hashAnnotation] = hash
		// The owner reference makes the ConfigMap die with its ManagedConfig
		// and routes ConfigMap events back to this reconciler (Owns below).
		return controllerutil.SetControllerReference(&mc, cm, r.Scheme)
	})
	if err != nil {
		return r.failStatus(ctx, &mc, fmt.Errorf("reconciling ConfigMap: %w", err))
	}
	if op != controllerutil.OperationResultNone {
		logger.Info("ConfigMap reconciled", "configmap", cmName, "operation", op)
	}

	// 3. If a target Deployment is named, stamp the config hash onto its pod
	// template. Changing a template annotation is the standard way to force
	// a rolling restart; if the hash is unchanged this write is a no-op.
	if mc.Spec.TargetDeployment != "" {
		var deploy appsv1.Deployment
		key := types.NamespacedName{Name: mc.Spec.TargetDeployment, Namespace: mc.Namespace}
		if err := r.Get(ctx, key, &deploy); err != nil {
			if apierrors.IsNotFound(err) {
				// The Deployment may simply not exist yet. Record the state
				// and requeue is unnecessary: when it appears, the next spec
				// change (or operator restart) reconciles it. Kept simple on
				// purpose; a Watch on Deployments is the roadmap item.
				logger.Info("target deployment not found, skipping rollout trigger", "deployment", key.Name)
			} else {
				return r.failStatus(ctx, &mc, fmt.Errorf("fetching target deployment: %w", err))
			}
		} else if deploy.Spec.Template.Annotations[hashAnnotation] != hash {
			patch := client.MergeFrom(deploy.DeepCopy())
			if deploy.Spec.Template.Annotations == nil {
				deploy.Spec.Template.Annotations = map[string]string{}
			}
			deploy.Spec.Template.Annotations[hashAnnotation] = hash
			if err := r.Patch(ctx, &deploy, patch); err != nil {
				return r.failStatus(ctx, &mc, fmt.Errorf("patching deployment: %w", err))
			}
			logger.Info("triggered rollout", "deployment", deploy.Name, "hash", hash)
		}
	}

	// 4. Write status last, so it reflects what actually happened.
	now := metav1.Now()
	mc.Status = platformv1alpha1.ManagedConfigStatus{
		ObservedGeneration: mc.Generation,
		ConfigMapName:      cmName,
		ConfigHash:         hash,
		Synced:             true,
		LastSyncTime:       &now,
	}
	if err := r.Status().Update(ctx, &mc); err != nil {
		return ctrl.Result{}, fmt.Errorf("updating status: %w", err)
	}
	return ctrl.Result{}, nil
}

// failStatus records a failed sync in status and returns the original error,
// so `kubectl get managedconfigs` shows SYNCED=false instead of hiding it.
func (r *ManagedConfigReconciler) failStatus(ctx context.Context, mc *platformv1alpha1.ManagedConfig, err error) (ctrl.Result, error) {
	mc.Status.Synced = false
	mc.Status.ObservedGeneration = mc.Generation
	if statusErr := r.Status().Update(ctx, mc); statusErr != nil {
		log.FromContext(ctx).Error(statusErr, "failed to record error status")
	}
	return ctrl.Result{}, err
}

// hashData returns a stable sha256 over the sorted key/value pairs, so the
// same data always yields the same hash regardless of map iteration order.
func hashData(data map[string]string) string {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte{0})
		h.Write([]byte(data[k]))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// SetupWithManager wires the reconciler into the manager: reconcile on
// ManagedConfig changes, and also on changes to ConfigMaps owned by one
// (that is what makes manual drift self-heal).
func (r *ManagedConfigReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&platformv1alpha1.ManagedConfig{}).
		Owns(&corev1.ConfigMap{}).
		Complete(r)
}
