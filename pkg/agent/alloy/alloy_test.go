// Copyright 2026 Hedgehog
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

package alloy

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.githedgehog.com/libmeta/pkg/tmpl"
)

func TestUnitTemplate(t *testing.T) {
	for _, tt := range []struct {
		name     string
		vrf      string
		expected string
	}{
		{
			name: "default-vrf",
			expected: `[Unit]
Description=Grafana Alloy
Wants=network-online.target
After=network-online.target

[Service]
User=alloy
ExecStart=/opt/hedgehog/bin/alloy run --server.http.listen-addr=10.0.0.1:7043 --cluster.enabled=false --disable-reporting --storage.path=/var/lib/alloy /etc/hedgehog/config.alloy
ExecReload=/usr/bin/env kill -HUP $MAINPID

Restart=always
RestartSec=5
TimeoutStopSec=20s
SendSIGKILL=no

[Install]
WantedBy=multi-user.target`,
		},
		{
			name: "mgmt-vrf",
			vrf:  "mgmt",
			expected: `[Unit]
Description=Grafana Alloy
Wants=network-online.target
After=network-online.target

[Service]
User=root
ExecStart=ip vrf exec mgmt setpriv --reuid=alloy --regid=alloy --init-groups --reset-env /opt/hedgehog/bin/alloy run --server.http.listen-addr=10.0.0.1:7043 --cluster.enabled=false --disable-reporting --storage.path=/var/lib/alloy /etc/hedgehog/config.alloy
SyslogIdentifier=alloy
ExecReload=/usr/bin/env kill -HUP $MAINPID

Restart=always
RestartSec=5
TimeoutStopSec=20s
SendSIGKILL=no

[Install]
WantedBy=multi-user.target`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			unit, err := tmpl.Render("systemd-unit", unitTemplate, unitTemplateConf{
				User:    "alloy",
				Binary:  "/opt/hedgehog/bin/alloy",
				Listen:  "10.0.0.1:7043",
				Storage: storagePath,
				Config:  "/etc/hedgehog/config.alloy",
				VRF:     tt.vrf,
			})
			require.NoError(t, err)
			require.Equal(t, tt.expected, string(unit))
		})
	}
}
