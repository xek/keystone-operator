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

package functional_test

import (
	"slices"
	"testing"

	"github.com/openstack-k8s-operators/keystone-operator/internal/controller"
)

// TestServiceUserRoles pins the roles that the KeystoneService controller grants
// to a service user: only the "service" role. The redundant "admin" grant must
// not come back, it handed every service user administrative rights in the
// service project.
func TestServiceUserRoles(t *testing.T) {
	roles := controller.ServiceUserRoles()

	if !slices.Equal(roles, []string{"service"}) {
		t.Fatalf("ServiceUserRoles() = %v, want [service]", roles)
	}
	if slices.Contains(roles, "admin") {
		t.Fatal("ServiceUserRoles() still grants the admin role to service users")
	}
}
