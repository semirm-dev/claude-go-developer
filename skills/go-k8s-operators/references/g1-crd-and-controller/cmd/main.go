// Kubernetes Operators
package main

import (
	"log"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	examplev1 "example.com/go-k8s-operators/g1-crd-and-controller/api/v1"
	"example.com/go-k8s-operators/g1-crd-and-controller/internal/widget"
)

func main() {
	ctrl.SetLogger(zap.New())

	// register the schemes, the types the manager can watch and handle
	scheme := runtime.NewScheme()
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(examplev1.AddToScheme(scheme))

	// create a new manager (it runs the controllers)
	// TODO: metrics, health probes and leader election before running it in production.
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{Scheme: scheme})
	if err != nil {
		log.Fatal(err)
	}

	// register the controller
	if err := (&widget.Reconciler{Client: mgr.GetClient(), Scheme: mgr.GetScheme()}).SetupWithManager(mgr); err != nil {
		log.Fatal(err)
	}

	// start the manager
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		log.Fatal(err)
	}
}
