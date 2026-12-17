# config-sync-operator

A small Kubernetes operator, written from scratch with
[controller-runtime](https://github.com/kubernetes-sigs/controller-runtime)
(no kubebuilder scaffolding), that turns a `ManagedConfig` custom resource
into a ConfigMap and rolls the consuming Deployment whenever the
configuration changes.

I operate Kubernetes workloads backed by operators in production; this
project is the authoring side of that pattern: a CRD, a level-based
reconciler, owner references, drift correction, and a status subresource,
kept deliberately small enough to read in one sitting.

## What it does

```yaml
apiVersion: platform.ravikant-sharma781.github.io/v1alpha1
kind: ManagedConfig
metadata:
  name: demo-app-settings
spec:
  data:
    LOG_LEVEL: info
    CACHE_TTL_SECONDS: "300"
  targetDeployment: demo-app
```

Declaring the resource above gives you:

- a ConfigMap `demo-app-settings-config` holding `spec.data`, owned by the
  `ManagedConfig` (deleted with it, garbage-collected by Kubernetes)
- **drift correction** - manual edits to that ConfigMap are reverted on the
  next reconcile, because the controller watches the ConfigMaps it owns
- **config-change rollouts** - a stable hash of the data is stamped onto the
  target Deployment's pod template annotations, so every data change triggers
  a rolling restart and pods never run stale config
- a status subresource (`kubectl get mcfg` shows SYNCED, HASH, CONFIGMAP)

## Run it

Requires a cluster (kind works fine) and Go 1.22+.

```bash
make install   # CRD + RBAC
make run       # run the controller against the current kubeconfig
make sample    # demo ManagedConfig + target Deployment
```

Then watch the mechanism:

```bash
kubectl get mcfg demo-app-settings          # SYNCED true, hash column
kubectl edit mcfg demo-app-settings         # change a value in spec.data
kubectl get pods -w                         # the demo-app pod rolls
kubectl delete configmap demo-app-settings-config
kubectl get configmap                       # it is back (drift correction)
```

## Design notes

- **Level-based, not edge-based.** `Reconcile` rebuilds the desired state
  from the `ManagedConfig` every time and compares with what exists. Missed
  or duplicate events are harmless; the controller converges.
- **`CreateOrUpdate` + owner reference** is the whole sync mechanism: one
  call handles create, update, and no-op cases, and the owner reference both
  garbage-collects the ConfigMap and routes its events back to the
  reconciler (`Owns(&corev1.ConfigMap{})`).
- **Rollouts via template annotation.** Patching a pod-template annotation
  with the config hash is the same technique `kubectl rollout restart` uses;
  an unchanged hash makes the patch a no-op.
- **Status written last**, from what actually happened, with
  `observedGeneration` so a reader can tell whether status refers to the
  latest spec.

## Roadmap

- Watch target Deployments so a late-created Deployment is annotated
  immediately (today it catches up on the next spec change)
- Validating webhook for `spec.data` key format
- Finalizer + optional orphaning of the ConfigMap on delete
- Helm chart and in-cluster Deployment manifests for the operator itself
