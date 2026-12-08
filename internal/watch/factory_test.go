// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package watch

import (
	"errors"
	"testing"

	"github.com/derailed/k9s/internal/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic/fake"
	kubefake "k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

func TestFactoryGetColdCache(t *testing.T) {
	rs := &unstructured.Unstructured{}
	rs.SetAPIVersion("apps/v1")
	rs.SetKind("ReplicaSet")
	rs.SetNamespace("ns1")
	rs.SetName("rs1")

	dial := fake.NewSimpleDynamicClientWithCustomListKinds(
		runtime.NewScheme(),
		map[schema.GroupVersionResource]string{client.RsGVR.GVR(): "ReplicaSetList"},
		rs,
	)
	// Informer LIST never succeeds, so the cache stays cold.
	dial.PrependReactor("list", "replicasets", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("slow list")
	})

	f := NewFactory(dynConn{dyn: dial})
	f.Start("ns1")
	defer f.Terminate()

	o, err := f.Get(client.RsGVR, "ns1/rs1", true, nil)
	require.NoError(t, err)
	assert.Equal(t, "rs1", o.(*unstructured.Unstructured).GetName())
}

func TestFactoryGetColdCachePod(t *testing.T) {
	pods := kubefake.NewSimpleClientset(&v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Namespace: "ns1", Name: "p1"},
	})
	// Informer LIST never succeeds, so the cache stays cold.
	pods.PrependReactor("list", "pods", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("slow list")
	})

	f := NewFactory(dynConn{dyn: fake.NewSimpleDynamicClient(runtime.NewScheme()), pods: pods})
	f.Start("ns1")
	defer f.Terminate()

	o, err := f.Get(client.PodGVR, "ns1/p1", true, nil)
	require.NoError(t, err)
	po, ok := o.(*v1.Pod)
	require.True(t, ok, "expected a typed pod, got %T", o)
	assert.Equal(t, "p1", po.Name)
	assert.Equal(t, podKind, po.Kind)
}
