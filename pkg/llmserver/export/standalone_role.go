// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package export

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/llmserver/recipe"
)

// Roles of a vLLM server when the work on a request is split over two
// servers without Kubernetes.
const (
	RolePrefill = rolePrefill
	RoleDecode  = roleDecode
)

// nixlSideChannelPort is where the engines of two servers agree on a transfer
// of the KV cache, as in the guide pd-disaggregation of llm-d.
const nixlSideChannelPort = 5600

// RoleRun is how a vLLM server of one role runs with plain Docker, on the
// network of its computer: the other server takes the KV cache from it, or
// gives it, on ports that the engine picks.
type RoleRun struct {
	// Env are the variables of the engine container, as NAME=value.
	Env []string
	// EnginePort is where the engine listens.
	EnginePort int
	// SidecarImage and SidecarArgs run the llm-d sidecar of a decode server,
	// which has the port that the router calls. Empty for a prefill server.
	SidecarImage string
	SidecarArgs  []string
}

// StandaloneRole checks that the recipe can run in a role and says how.
// address is the IPv4 address of this computer for the other servers, and
// port is where the router calls the server.
func StandaloneRole(r *recipe.Recipe, role, address string, port int, gpu string) (*RoleRun, error) {
	if r == nil {
		return nil, errors.New("recipe is required")
	}
	if role != rolePrefill && role != roleDecode {
		return nil, fmt.Errorf("--role %s: use %s or %s", role, rolePrefill, roleDecode)
	}
	command := strings.Join(r.Engine.Command, " ")
	ip := net.ParseIP(strings.TrimSpace(address))
	switch {
	case r.Engine.Kind != recipe.EngineVLLM:
		return nil, fmt.Errorf("--role works with the engine vllm: recipe %q is kind %s", r.ID, r.Engine.Kind)
	case !strings.EqualFold(strings.TrimSpace(gpu), "cuda"):
		return nil, errors.New("--role needs --gpu cuda")
	case strings.TrimSpace(address) == "":
		return nil, errors.New("--role needs --address: the IPv4 address of this computer " +
			"that the other servers can reach, for example --address 10.0.0.10")
	case ip == nil || ip.To4() == nil:
		return nil, fmt.Errorf("--address %s is not an IPv4 address, for example 10.0.0.10", address)
	case ip.IsLoopback() || ip.IsUnspecified():
		return nil, fmt.Errorf("--address %s: the other servers cannot reach this computer there. "+
			"Use its address in the network of the servers", address)
	case !strings.Contains(command, kvTransferEnv) || !strings.Contains(command, portEnv):
		return nil, fmt.Errorf("recipe %q cannot use --role: its engine.command does not read %s and %s. "+
			"The stock recipe vllm does (kdeps upgrade gets the newest one)", r.ID, kvTransferEnv, portEnv)
	case role == roleDecode && port == decodeEnginePort:
		return nil, fmt.Errorf("--port %d is the port of the engine behind the sidecar: use another one", port)
	}
	run := &RoleRun{EnginePort: port}
	kvRole := "kv_producer"
	if role == roleDecode {
		kvRole = "kv_consumer"
		run.EnginePort = decodeEnginePort
		run.SidecarImage = sidecarImage
		run.SidecarArgs = []string{
			"--port=" + strconv.Itoa(port),
			"--model-server-port=" + strconv.Itoa(decodeEnginePort),
			"--kv-connector=nixlv2",
			"--secure-serving=false",
		}
	}
	run.Env = []string{
		portEnv + "=" + strconv.Itoa(run.EnginePort),
		kvTransferEnv + `={"kv_connector":"NixlConnector","kv_role":"` + kvRole + `","kv_buffer_device":"cuda"}`,
		// The other server connects to this address to take the KV cache.
		"VLLM_NIXL_SIDE_CHANNEL_HOST=" + ip.To4().String(),
		"VLLM_NIXL_SIDE_CHANNEL_PORT=" + strconv.Itoa(nixlSideChannelPort),
		// The sidecar keeps an idle connection for 90 seconds: vLLM must not
		// close it first.
		"VLLM_HTTP_TIMEOUT_KEEP_ALIVE=120",
	}
	return run, nil
}
