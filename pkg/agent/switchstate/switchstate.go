// Copyright 2023 Hedgehog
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

package switchstate

import (
	"fmt"
	"net/http"
	"regexp"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	dto "github.com/prometheus/client_model/go"
	agentapi "go.githedgehog.com/fabric/api/agent/v1beta1"
)

const (
	MetricNamespace = "fabric"
	MetricSubsystem = "agent"
)

type Registry struct {
	reg *prometheus.Registry

	stateSync sync.RWMutex
	state     *agentapi.SwitchState

	NOSInfo *prometheus.GaugeVec

	InterfaceMetrics   InterfaceMetrics
	InterfaceCounters  InterfaceCounters
	TransceiverMetrics TransceiverMetrics
	BGPNeighborMetrics BGPNeighborMetrics
	BFDPeerMetrics     BFDPeerMetrics
	LLDPMetrics        LLDPMetrics
	PlatformMetrics    PlatformMetrics
	CriticalResources  CRMMetrics

	RoCEEnabled prometheus.Gauge

	AgentMetrics AgentMetrics
}

type InterfaceMetrics struct {
	Enabled      *prometheus.GaugeVec
	AdminStatus  *prometheus.GaugeVec
	OperStatus   *prometheus.GaugeVec
	LastChange   *prometheus.GaugeVec
	RateInterval *prometheus.GaugeVec
}

type InterfaceCounters struct {
	InBits                       *prometheus.GaugeVec
	InBitsPerSecond              *prometheus.GaugeVec
	InBroadcastPkts              *prometheus.GaugeVec
	InDiscards                   *prometheus.GaugeVec
	InErrors                     *prometheus.GaugeVec
	InMulticastPkts              *prometheus.GaugeVec
	InOctets                     *prometheus.GaugeVec
	InOctetsPerSecond            *prometheus.GaugeVec
	InPkts                       *prometheus.GaugeVec
	InPktsPerSecond              *prometheus.GaugeVec
	InUnicastPkts                *prometheus.GaugeVec
	InUtilization                *prometheus.GaugeVec
	LastClear                    *prometheus.GaugeVec
	OutBits                      *prometheus.GaugeVec
	OutBitsPerSecond             *prometheus.GaugeVec
	OutBroadcastPkts             *prometheus.GaugeVec
	OutDiscards                  *prometheus.GaugeVec
	OutErrors                    *prometheus.GaugeVec
	OutMulticastPkts             *prometheus.GaugeVec
	OutOctets                    *prometheus.GaugeVec
	OutOctetsPerSecond           *prometheus.GaugeVec
	OutPkts                      *prometheus.GaugeVec
	OutPktsPerSecond             *prometheus.GaugeVec
	OutUnicastPkts               *prometheus.GaugeVec
	OutUtilization               *prometheus.GaugeVec
	QueueDroppedBits             *prometheus.GaugeVec
	QueueDroppedOctets           *prometheus.GaugeVec
	QueueDroppedPkts             *prometheus.GaugeVec
	QueueECNMarkedBits           *prometheus.GaugeVec
	QueueECNMarkedOctets         *prometheus.GaugeVec
	QueueECNMarkedPkts           *prometheus.GaugeVec
	QueuePeriodicWatermark       *prometheus.GaugeVec
	QueuePersistentWatermark     *prometheus.GaugeVec
	QueueTransmitBits            *prometheus.GaugeVec
	QueueTransmitBitsPerSecond   *prometheus.GaugeVec
	QueueTransmitOctets          *prometheus.GaugeVec
	QueueTransmitOctetsPerSecond *prometheus.GaugeVec
	QueueTransmitPkts            *prometheus.GaugeVec
	QueueTransmitPktsPerSecond   *prometheus.GaugeVec
	QueueWatermark               *prometheus.GaugeVec
	QueueWREDDroppedPkts         *prometheus.GaugeVec
	QueuePFCStormDetected        *prometheus.GaugeVec
	QueuePFCStormRestored        *prometheus.GaugeVec
	QueuePFCRxDroppedPkts        *prometheus.GaugeVec
	QueuePFCTxDroppedPkts        *prometheus.GaugeVec
	PFCEnabled                   *prometheus.GaugeVec
	PFCPauseFramesRx             *prometheus.GaugeVec
	PFCPauseFramesTx             *prometheus.GaugeVec
}

type TransceiverMetrics struct {
	AlarmRxPowerHi   *prometheus.GaugeVec
	AlarmRxPowerLo   *prometheus.GaugeVec
	AlarmTempHi      *prometheus.GaugeVec
	AlarmTempLo      *prometheus.GaugeVec
	AlarmTxBiasHi    *prometheus.GaugeVec
	AlarmTxBiasLo    *prometheus.GaugeVec
	AlarmTxPowerHi   *prometheus.GaugeVec
	AlarmTxPowerLo   *prometheus.GaugeVec
	AlarmVoltHi      *prometheus.GaugeVec
	AlarmVoltLo      *prometheus.GaugeVec
	InPower          *prometheus.GaugeVec
	OutPower         *prometheus.GaugeVec
	Temperature      *prometheus.GaugeVec
	Bias             *prometheus.GaugeVec
	Voltage          *prometheus.GaugeVec
	WarningRxPowerHi *prometheus.GaugeVec
	WarningRxPowerLo *prometheus.GaugeVec
	WarningTempHi    *prometheus.GaugeVec
	WarningTempLo    *prometheus.GaugeVec
	WarningTxBiasHi  *prometheus.GaugeVec
	WarningTxBiasLo  *prometheus.GaugeVec
	WarningTxPowerHi *prometheus.GaugeVec
	WarningTxPowerLo *prometheus.GaugeVec
	WarningVoltHi    *prometheus.GaugeVec
	WarningVoltLo    *prometheus.GaugeVec

	// Always reported, so that an empty port is visible as such
	Present *prometheus.GaugeVec
	// Per present transceiver, the ones that are gone or swapped are dropped on the next collection
	Active *prometheus.GaugeVec
	// Only for the transceivers reporting a CMIS status at all, the rest have nothing to be ready for
	CMISReady *prometheus.GaugeVec
	// Per present transceiver, what it reports about itself that isn't a measurement, always 1
	Info *prometheus.GaugeVec
}

type BGPNeighborMetrics struct {
	ConnectionsDropped     *prometheus.GaugeVec
	Enabled                *prometheus.GaugeVec
	EstablishedTransitions *prometheus.GaugeVec
	PeerType               *prometheus.GaugeVec
	SessionState           *prometheus.GaugeVec
	Messages               BGPNeighborMetricsMessages
	Prefixes               BGPNeighborMetricsPrefixes
}

type BGPNeighborMetricsMessages struct {
	Received BGPNeighborMetricsMessagesCounters
	Sent     BGPNeighborMetricsMessagesCounters
}

type BGPNeighborMetricsPrefixes struct {
	Received          *prometheus.GaugeVec
	ReceivedPrePolicy *prometheus.GaugeVec
	Sent              *prometheus.GaugeVec
	Limit             *prometheus.GaugeVec
}

type BGPNeighborMetricsMessagesCounters struct {
	Capability   *prometheus.GaugeVec
	Keepalive    *prometheus.GaugeVec
	Notification *prometheus.GaugeVec
	Open         *prometheus.GaugeVec
	RouteRefresh *prometheus.GaugeVec
	Update       *prometheus.GaugeVec
}

type BFDPeerMetrics struct {
	SessionState       *prometheus.GaugeVec
	FailureTransitions *prometheus.GaugeVec
}

type LLDPMetrics struct {
	// Always reported, so that a port without neighbors is visible as such
	Neighbors *prometheus.GaugeVec

	// Per neighbor, the ones that are gone are dropped on the next collection
	LastUpdate *prometheus.GaugeVec
	TTL        *prometheus.GaugeVec

	// Per neighbor, what it reports about itself that isn't a measurement, always 1
	Info *prometheus.GaugeVec
}

type PlatformMetrics struct {
	Fan         PlatformFanMetrics
	PSU         PlatformPSUMetrics
	Temperature PlatformTemperatureMetrics

	// What the switch reports about its hardware, always 1
	Info *prometheus.GaugeVec
}

type PlatformFanMetrics struct {
	Speed    *prometheus.GaugeVec
	Presence *prometheus.GaugeVec
	Status   *prometheus.GaugeVec
}

type PlatformPSUMetrics struct {
	InputCurrent  *prometheus.GaugeVec
	InputPower    *prometheus.GaugeVec
	InputVoltage  *prometheus.GaugeVec
	OutputCurrent *prometheus.GaugeVec
	OutputPower   *prometheus.GaugeVec
	OutputVoltage *prometheus.GaugeVec
	Presence      *prometheus.GaugeVec
	Status        *prometheus.GaugeVec
}

type PlatformTemperatureMetrics struct {
	Temperature           *prometheus.GaugeVec
	HighThreshold         *prometheus.GaugeVec
	CriticalHighThreshold *prometheus.GaugeVec
	LowThreshold          *prometheus.GaugeVec
	CriticalLowThreshold  *prometheus.GaugeVec
}

type CRMMetrics struct {
	ACLStats CRMACLStatsMetrics
	Stats    CRMStatsMetrics
}

type CRMACLStatsMetrics struct {
	GroupsAvailable *prometheus.GaugeVec
	GroupsUsed      *prometheus.GaugeVec
	TablesAvailable *prometheus.GaugeVec
	TablesUsed      *prometheus.GaugeVec
}

type CRMStatsMetrics struct {
	DnatEntriesAvailable         prometheus.Gauge
	DnatEntriesUsed              prometheus.Gauge
	FdbEntriesAvailable          prometheus.Gauge
	FdbEntriesUsed               prometheus.Gauge
	IpmcEntriesAvailable         prometheus.Gauge
	IpmcEntriesUsed              prometheus.Gauge
	Ipv4NeighborsAvailable       prometheus.Gauge
	Ipv4NeighborsUsed            prometheus.Gauge
	Ipv4NexthopsAvailable        prometheus.Gauge
	Ipv4NexthopsUsed             prometheus.Gauge
	Ipv4RoutesAvailable          prometheus.Gauge
	Ipv4RoutesUsed               prometheus.Gauge
	Ipv6NeighborsAvailable       prometheus.Gauge
	Ipv6NeighborsUsed            prometheus.Gauge
	Ipv6NexthopsAvailable        prometheus.Gauge
	Ipv6NexthopsUsed             prometheus.Gauge
	Ipv6RoutesAvailable          prometheus.Gauge
	Ipv6RoutesUsed               prometheus.Gauge
	NexthopGroupMembersAvailable prometheus.Gauge
	NexthopGroupMembersUsed      prometheus.Gauge
	NexthopGroupsAvailable       prometheus.Gauge
	NexthopGroupsUsed            prometheus.Gauge
	SnatEntriesAvailable         prometheus.Gauge
	SnatEntriesUsed              prometheus.Gauge
}

type AgentMetrics struct {
	HeartbeatsTotal     prometheus.Counter
	Generation          prometheus.Gauge
	Version             *prometheus.GaugeVec
	HeartbeatDuration   prometheus.Histogram
	ConfigApplyDuration prometheus.Histogram
	KubeApplyDuration   prometheus.Histogram
}

func NewRegistry() *Registry {
	reg := prometheus.NewRegistry()
	autoreg := promauto.With(reg)

	labels := prometheus.Labels{}

	newInterfaceGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"interface", "transceiver"})
	}

	newInterfaceQueueGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"interface", "queue", "transceiver"})
	}

	newInterfacePriorityGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"interface", "priority", "transceiver"})
	}

	newTransceiverGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"transceiver"})
	}

	newTransceiverWithLaneGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"transceiver", "lane"})
	}

	newTransceiverInfoGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{
			"transceiver", "descr", "vendor", "vendor_part", "serial", "vendor_rev", "vendor_oui",
			"firmware", "form_factor", "conn_type", "cable_class", "length", "cmis_rev",
		})
	}

	newBGPNeighborGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"vrf", "neighbor"})
	}

	newBGPNeighborPrefixesGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"vrf", "neighbor", "afisafi"})
	}

	newBFDPeerGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"vrf", "peer"})
	}

	newLLDPNeighborGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"interface", "sys_name", "port", "mac", "transceiver"})
	}

	newLLDPNeighborInfoGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"interface", "sys_name", "port", "mac", "chassis", "sys_descr", "manuf", "model", "serial", "transceiver"})
	}

	newPlatformGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"name"})
	}

	newCRMACLStatsGaugeVec := func(name string, help string) *prometheus.GaugeVec {
		return autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		}, []string{"direction", "type"})
	}

	newCRMStatsGaugeVec := func(name string, help string) prometheus.Gauge {
		return autoreg.NewGauge(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        name,
			Help:        help,
			ConstLabels: labels,
		})
	}

	r := &Registry{
		reg: reg,

		InterfaceMetrics: InterfaceMetrics{
			Enabled:      newInterfaceGaugeVec("interface_enabled", "Whether the interface is enabled"),
			AdminStatus:  newInterfaceGaugeVec("interface_admin_status", "Admin status of the interface"),
			OperStatus:   newInterfaceGaugeVec("interface_oper_status", "Operational status of the interface"),
			LastChange:   newInterfaceGaugeVec("interface_last_change", "Time of last change in interface status"),
			RateInterval: newInterfaceGaugeVec("interface_rate_interval", "Rate interval for interface counters"),
		},
		InterfaceCounters: InterfaceCounters{
			InBits:                       newInterfaceGaugeVec("interface_in_bits", "Incoming bits"),
			InBitsPerSecond:              newInterfaceGaugeVec("interface_in_bits_per_second", "Incoming bits per second"),
			InBroadcastPkts:              newInterfaceGaugeVec("interface_in_broadcast_pkts", "Incoming broadcast packets"),
			InDiscards:                   newInterfaceGaugeVec("interface_in_discards", "Incoming discards"),
			InErrors:                     newInterfaceGaugeVec("interface_in_errors", "Incoming errors"),
			InMulticastPkts:              newInterfaceGaugeVec("interface_in_multicast_pkts", "Incoming multicast packets"),
			InOctets:                     newInterfaceGaugeVec("interface_in_octets", "Incoming octets"),
			InOctetsPerSecond:            newInterfaceGaugeVec("interface_in_octets_per_second", "Incoming octets per second"),
			InPkts:                       newInterfaceGaugeVec("interface_in_pkts", "Incoming packets"),
			InPktsPerSecond:              newInterfaceGaugeVec("interface_in_pkts_per_second", "Incoming packets per second"),
			InUnicastPkts:                newInterfaceGaugeVec("interface_in_unicast_pkts", "Incoming unicast packets"),
			InUtilization:                newInterfaceGaugeVec("interface_in_utilization", "Incoming utilization"),
			LastClear:                    newInterfaceGaugeVec("interface_last_clear", "Time of last counter clear"),
			OutBits:                      newInterfaceGaugeVec("interface_out_bits", "Outgoing bits"),
			OutBitsPerSecond:             newInterfaceGaugeVec("interface_out_bits_per_second", "Outgoing bits per second"),
			OutBroadcastPkts:             newInterfaceGaugeVec("interface_out_broadcast_pkts", "Outgoing broadcast packets"),
			OutDiscards:                  newInterfaceGaugeVec("interface_out_discards", "Outgoing discards"),
			OutErrors:                    newInterfaceGaugeVec("interface_out_errors", "Outgoing errors"),
			OutMulticastPkts:             newInterfaceGaugeVec("interface_out_multicast_pkts", "Outgoing multicast packets"),
			OutOctets:                    newInterfaceGaugeVec("interface_out_octets", "Outgoing octets"),
			OutOctetsPerSecond:           newInterfaceGaugeVec("interface_out_octets_per_second", "Outgoing octets per second"),
			OutPkts:                      newInterfaceGaugeVec("interface_out_pkts", "Outgoing packets"),
			OutPktsPerSecond:             newInterfaceGaugeVec("interface_out_pkts_per_second", "Outgoing packets per second"),
			OutUnicastPkts:               newInterfaceGaugeVec("interface_out_unicast_pkts", "Outgoing unicast packets"),
			OutUtilization:               newInterfaceGaugeVec("interface_out_utilization", "Outgoing utilization"),
			QueueDroppedBits:             newInterfaceQueueGaugeVec("interface_queue_dropped_bits", "Queue dropped bits"),
			QueueDroppedOctets:           newInterfaceQueueGaugeVec("interface_queue_dropped_octets", "Queue dropped octets"),
			QueueDroppedPkts:             newInterfaceQueueGaugeVec("interface_queue_dropped_pkts", "Queue dropped packets"),
			QueueECNMarkedBits:           newInterfaceQueueGaugeVec("interface_queue_ecn_marked_bits", "Queue ECN marked bits"),
			QueueECNMarkedOctets:         newInterfaceQueueGaugeVec("interface_queue_ecn_marked_octets", "Queue ECN marked octets"),
			QueueECNMarkedPkts:           newInterfaceQueueGaugeVec("interface_queue_ecn_marked_pkts", "Queue ECN marked packets"),
			QueuePeriodicWatermark:       newInterfaceQueueGaugeVec("interface_queue_periodic_watermark", "Queue periodic watermark"),
			QueuePersistentWatermark:     newInterfaceQueueGaugeVec("interface_queue_persistent_watermark", "Queue persistent watermark"),
			QueueTransmitBits:            newInterfaceQueueGaugeVec("interface_queue_transmit_bits", "Queue transmit bits"),
			QueueTransmitBitsPerSecond:   newInterfaceQueueGaugeVec("interface_queue_transmit_bits_per_second", "Queue transmit bits per second"),
			QueueTransmitOctets:          newInterfaceQueueGaugeVec("interface_queue_transmit_octets", "Queue transmit octets"),
			QueueTransmitOctetsPerSecond: newInterfaceQueueGaugeVec("interface_queue_transmit_octets_per_second", "Queue transmit octets per second"),
			QueueTransmitPkts:            newInterfaceQueueGaugeVec("interface_queue_transmit_pkts", "Queue transmit packets"),
			QueueTransmitPktsPerSecond:   newInterfaceQueueGaugeVec("interface_queue_transmit_pkts_per_second", "Queue transmit packets per second"),
			QueueWatermark:               newInterfaceQueueGaugeVec("interface_queue_watermark", "Queue watermark"),
			QueueWREDDroppedPkts:         newInterfaceQueueGaugeVec("interface_queue_wred_dropped_pkts", "Queue WRED dropped packets"),
			QueuePFCStormDetected:        newInterfaceQueueGaugeVec("interface_queue_pfc_storm_detected", "Number of PFC storms detected on the queue by the PFC watchdog"),
			QueuePFCStormRestored:        newInterfaceQueueGaugeVec("interface_queue_pfc_storm_restored", "Number of PFC storms on the queue the PFC watchdog restored from"),
			QueuePFCRxDroppedPkts:        newInterfaceQueueGaugeVec("interface_queue_pfc_rx_dropped_pkts", "Packets received on the queue dropped by the PFC watchdog"),
			QueuePFCTxDroppedPkts:        newInterfaceQueueGaugeVec("interface_queue_pfc_tx_dropped_pkts", "Packets to transmit on the queue dropped by the PFC watchdog"),
			PFCEnabled:                   newInterfacePriorityGaugeVec("interface_pfc_enabled", "Whether PFC is enabled for the priority"),
			PFCPauseFramesRx:             newInterfacePriorityGaugeVec("interface_pfc_pause_frames_rx", "PFC pause frames received for the priority"),
			PFCPauseFramesTx:             newInterfacePriorityGaugeVec("interface_pfc_pause_frames_tx", "PFC pause frames transmitted for the priority"),
		},
		TransceiverMetrics: TransceiverMetrics{
			AlarmRxPowerHi:   newTransceiverGaugeVec("transceiver_alarm_rx_power_hi", "Alarm rx power hi"),
			AlarmRxPowerLo:   newTransceiverGaugeVec("transceiver_alarm_rx_power_lo", "Alarm rx power lo"),
			AlarmTempHi:      newTransceiverGaugeVec("transceiver_alarm_temp_hi", "Alarm temp hi"),
			AlarmTempLo:      newTransceiverGaugeVec("transceiver_alarm_temp_lo", "Alarm temp lo"),
			AlarmTxBiasHi:    newTransceiverGaugeVec("transceiver_alarm_tx_bias_hi", "Alarm tx bias hi"),
			AlarmTxBiasLo:    newTransceiverGaugeVec("transceiver_alarm_tx_bias_lo", "Alarm tx bias lo"),
			AlarmTxPowerHi:   newTransceiverGaugeVec("transceiver_alarm_tx_power_hi", "Alarm tx power hi"),
			AlarmTxPowerLo:   newTransceiverGaugeVec("transceiver_alarm_tx_power_lo", "Alarm tx power lo"),
			AlarmVoltHi:      newTransceiverGaugeVec("transceiver_alarm_volt_hi", "Alarm volt hi"),
			AlarmVoltLo:      newTransceiverGaugeVec("transceiver_alarm_volt_lo", "Alarm volt lo"),
			InPower:          newTransceiverWithLaneGaugeVec("transceiver_in_power", "Transceiver Input Power"),
			OutPower:         newTransceiverWithLaneGaugeVec("transceiver_out_power", "Transceiver Output Power"),
			Temperature:      newTransceiverGaugeVec("transceiver_temperature", "Temperature"),
			Bias:             newTransceiverWithLaneGaugeVec("transceiver_bias", "Transceiver bias"),
			Voltage:          newTransceiverGaugeVec("transceiver_voltage", "Voltage"),
			WarningRxPowerHi: newTransceiverGaugeVec("transceiver_warning_rx_power_hi", "Warning rx power hi"),
			WarningRxPowerLo: newTransceiverGaugeVec("transceiver_warning_rx_power_lo", "Warning rx power lo"),
			WarningTempHi:    newTransceiverGaugeVec("transceiver_warning_temp_hi", "Warning temp hi"),
			WarningTempLo:    newTransceiverGaugeVec("transceiver_warning_temp_lo", "Warning temp lo"),
			WarningTxBiasHi:  newTransceiverGaugeVec("transceiver_warning_tx_bias_hi", "Warning tx bias hi"),
			WarningTxBiasLo:  newTransceiverGaugeVec("transceiver_warning_tx_bias_lo", "Warning tx bias lo"),
			WarningTxPowerHi: newTransceiverGaugeVec("transceiver_warning_tx_power_hi", "Warning tx power hi"),
			WarningTxPowerLo: newTransceiverGaugeVec("transceiver_warning_tx_power_lo", "Warning tx power lo"),
			WarningVoltHi:    newTransceiverGaugeVec("transceiver_warning_volt_hi", "Warning volt hi"),
			WarningVoltLo:    newTransceiverGaugeVec("transceiver_warning_volt_lo", "Warning volt lo"),
			Present:          newTransceiverGaugeVec("transceiver_present", "Whether a transceiver is present in the port"),
			Active:           newTransceiverGaugeVec("transceiver_active", "Whether the present transceiver is active"),
			CMISReady:        newTransceiverGaugeVec("transceiver_cmis_ready", "Whether the CMIS state of the transceiver is ready"),
			Info: newTransceiverInfoGaugeVec("transceiver_info",
				"Transceiver vendor, part, serial and other identifying information, always 1"),
		},
		BGPNeighborMetrics: BGPNeighborMetrics{
			ConnectionsDropped:     newBGPNeighborGaugeVec("bgp_neighbor_connections_dropped", "Number of dropped BGP connections"),
			Enabled:                newBGPNeighborGaugeVec("bgp_neighbor_enabled", "Whether the BGP neighbor is enabled"),
			EstablishedTransitions: newBGPNeighborGaugeVec("bgp_neighbor_established_transitions", "Number of established BGP neighbor transitions"),
			PeerType:               newBGPNeighborGaugeVec("bgp_neighbor_peer_type", "Type of BGP peer"),
			SessionState:           newBGPNeighborGaugeVec("bgp_neighbor_session_state", "State of BGP session"),
			Messages: BGPNeighborMetricsMessages{
				Received: BGPNeighborMetricsMessagesCounters{
					Capability:   newBGPNeighborGaugeVec("bgp_neighbor_messages_received_capability", "Number of received BGP capability messages"),
					Keepalive:    newBGPNeighborGaugeVec("bgp_neighbor_messages_received_keepalive", "Number of received BGP keepalive messages"),
					Notification: newBGPNeighborGaugeVec("bgp_neighbor_messages_received_notification", "Number of received BGP notification messages"),
					Open:         newBGPNeighborGaugeVec("bgp_neighbor_messages_received_open", "Number of received BGP open messages"),
					RouteRefresh: newBGPNeighborGaugeVec("bgp_neighbor_messages_received_route_refresh", "Number of received BGP route refresh messages"),
					Update:       newBGPNeighborGaugeVec("bgp_neighbor_messages_received_update", "Number of received BGP update messages"),
				},
				Sent: BGPNeighborMetricsMessagesCounters{
					Capability:   newBGPNeighborGaugeVec("bgp_neighbor_messages_sent_capability", "Number of sent BGP capability messages"),
					Keepalive:    newBGPNeighborGaugeVec("bgp_neighbor_messages_sent_keepalive", "Number of sent BGP keepalive messages"),
					Notification: newBGPNeighborGaugeVec("bgp_neighbor_messages_sent_notification", "Number of sent BGP notification messages"),
					Open:         newBGPNeighborGaugeVec("bgp_neighbor_messages_sent_open", "Number of sent BGP open messages"),
					RouteRefresh: newBGPNeighborGaugeVec("bgp_neighbor_messages_sent_route_refresh", "Number of sent BGP route refresh messages"),
					Update:       newBGPNeighborGaugeVec("bgp_neighbor_messages_sent_update", "Number of sent BGP update messages"),
				},
			},
			Prefixes: BGPNeighborMetricsPrefixes{
				Received:          newBGPNeighborPrefixesGaugeVec("bgp_neighbor_prefixes_received", "Number of received BGP prefixes"),
				ReceivedPrePolicy: newBGPNeighborPrefixesGaugeVec("bgp_neighbor_prefixes_received_pre_policy", "Number of received BGP prefixes pre-policy"),
				Sent:              newBGPNeighborPrefixesGaugeVec("bgp_neighbor_prefixes_sent", "Number of sent BGP prefixes"),
				Limit:             newBGPNeighborPrefixesGaugeVec("bgp_neighbor_prefixes_limit", "Most BGP prefixes accepted, 0 without a limit"),
			},
		},
		BFDPeerMetrics: BFDPeerMetrics{
			SessionState:       newBFDPeerGaugeVec("bfd_peer_session_state", "State of BFD peer session"),
			FailureTransitions: newBFDPeerGaugeVec("bfd_peer_failure_transitions", "Number of BFD peer failure transitions"),
		},
		LLDPMetrics: LLDPMetrics{
			Neighbors:  newInterfaceGaugeVec("lldp_neighbors", "Number of LLDP neighbors seen on the interface"),
			LastUpdate: newLLDPNeighborGaugeVec("lldp_neighbor_last_update_timestamp_seconds", "Time the LLDP neighbor was last updated"),
			TTL:        newLLDPNeighborGaugeVec("lldp_neighbor_ttl_seconds", "TTL advertised by the LLDP neighbor"),
			Info:       newLLDPNeighborInfoGaugeVec("lldp_neighbor_info", "What the LLDP neighbor reports about itself, always 1"),
		},
		NOSInfo: autoreg.NewGaugeVec(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        "nos_info",
			Help:        "What the NOS reports about itself and its normalized type and version, always 1",
			ConstLabels: labels,
		}, []string{"type", "version", "reported_name", "reported_version", "kernel"}),
		PlatformMetrics: PlatformMetrics{
			Info: autoreg.NewGaugeVec(prometheus.GaugeOpts{
				Namespace:   MetricNamespace,
				Subsystem:   MetricSubsystem,
				Name:        "platform_info",
				Help:        "What the switch reports about its hardware, always 1",
				ConstLabels: labels,
			}, []string{"platform", "hwsku", "asic", "manufacturer", "hardware_version", "serial"}),
			Fan: PlatformFanMetrics{
				Speed:    newPlatformGaugeVec("platform_fan_speed", "Fan speed"),
				Presence: newPlatformGaugeVec("platform_fan_presence", "Fan presence"),
				Status:   newPlatformGaugeVec("platform_fan_status", "Fan status"),
			},
			PSU: PlatformPSUMetrics{
				InputCurrent:  newPlatformGaugeVec("platform_psu_input_current", "PSU input current"),
				InputPower:    newPlatformGaugeVec("platform_psu_input_power", "PSU input power"),
				InputVoltage:  newPlatformGaugeVec("platform_psu_input_voltage", "PSU input voltage"),
				OutputCurrent: newPlatformGaugeVec("platform_psu_output_current", "PSU output current"),
				OutputPower:   newPlatformGaugeVec("platform_psu_output_power", "PSU output power"),
				OutputVoltage: newPlatformGaugeVec("platform_psu_output_voltage", "PSU output voltage"),
				Presence:      newPlatformGaugeVec("platform_psu_presence", "PSU presence"),
				Status:        newPlatformGaugeVec("platform_psu_status", "PSU status"),
			},
			Temperature: PlatformTemperatureMetrics{
				Temperature:           newPlatformGaugeVec("platform_sensor_temperature", "Sensor temperature"),
				HighThreshold:         newPlatformGaugeVec("platform_sensor_high_threshold", "Sensor high threshold"),
				CriticalHighThreshold: newPlatformGaugeVec("platform_sensor_critical_high_threshold", "Sensor critical high threshold"),
				LowThreshold:          newPlatformGaugeVec("platform_sensor_low_threshold", "Sensor low threshold"),
				CriticalLowThreshold:  newPlatformGaugeVec("platform_sensor_critical_low_threshold", "Sensor critical low threshold"),
			},
		},
		CriticalResources: CRMMetrics{
			ACLStats: CRMACLStatsMetrics{
				GroupsAvailable: newCRMACLStatsGaugeVec("critical_resource_acl_groups_available", "Number of available groups"),
				GroupsUsed:      newCRMACLStatsGaugeVec("critical_resource_acl_groups_used", "Number of used groups"),
				TablesAvailable: newCRMACLStatsGaugeVec("critical_resource_acl_tables_available", "Number of available tables"),
				TablesUsed:      newCRMACLStatsGaugeVec("critical_resource_acl_tables_used", "Number of used tables"),
			},
			Stats: CRMStatsMetrics{
				DnatEntriesAvailable:         newCRMStatsGaugeVec("critical_resource_dnat_entries_available", "Number of available DNAT entries"),
				DnatEntriesUsed:              newCRMStatsGaugeVec("critical_resource_dnat_entries_used", "Number of used DNAT entries"),
				FdbEntriesAvailable:          newCRMStatsGaugeVec("critical_resource_fdb_entries_available", "Number of available FDB entries"),
				FdbEntriesUsed:               newCRMStatsGaugeVec("critical_resource_fdb_entries_used", "Number of used FDB entries"),
				IpmcEntriesAvailable:         newCRMStatsGaugeVec("critical_resource_ipmc_entries_available", "Number of available IPMC entries"),
				IpmcEntriesUsed:              newCRMStatsGaugeVec("critical_resource_ipmc_entries_used", "Number of used IPMC entries"),
				Ipv4NeighborsAvailable:       newCRMStatsGaugeVec("critical_resource_ipv4_neighbors_available", "Number of available IPv4 neighbors"),
				Ipv4NeighborsUsed:            newCRMStatsGaugeVec("critical_resource_ipv4_neighbors_used", "Number of used IPv4 neighbors"),
				Ipv4NexthopsAvailable:        newCRMStatsGaugeVec("critical_resource_ipv4_nexthops_available", "Number of available IPv4 nexthops"),
				Ipv4NexthopsUsed:             newCRMStatsGaugeVec("critical_resource_ipv4_nexthops_used", "Number of used IPv4 nexthops"),
				Ipv4RoutesAvailable:          newCRMStatsGaugeVec("critical_resource_ipv4_routes_available", "Number of available IPv4 routes"),
				Ipv4RoutesUsed:               newCRMStatsGaugeVec("critical_resource_ipv4_routes_used", "Number of used IPv4 routes"),
				Ipv6NeighborsAvailable:       newCRMStatsGaugeVec("critical_resource_ipv6_neighbors_available", "Number of available IPv6 neighbors"),
				Ipv6NeighborsUsed:            newCRMStatsGaugeVec("critical_resource_ipv6_neighbors_used", "Number of used IPv6 neighbors"),
				Ipv6NexthopsAvailable:        newCRMStatsGaugeVec("critical_resource_ipv6_nexthops_available", "Number of available IPv6 nexthops"),
				Ipv6NexthopsUsed:             newCRMStatsGaugeVec("critical_resource_ipv6_nexthops_used", "Number of used IPv6 nexthops"),
				Ipv6RoutesAvailable:          newCRMStatsGaugeVec("critical_resource_ipv6_routes_available", "Number of available IPv6 routes"),
				Ipv6RoutesUsed:               newCRMStatsGaugeVec("critical_resource_ipv6_routes_used", "Number of used IPv6 routes"),
				NexthopGroupMembersAvailable: newCRMStatsGaugeVec("critical_resource_nexthop_group_members_available", "Number of available nexthop group members"),
				NexthopGroupMembersUsed:      newCRMStatsGaugeVec("critical_resource_nexthop_group_members_used", "Number of used nexthop group members"),
				NexthopGroupsAvailable:       newCRMStatsGaugeVec("critical_resource_nexthop_groups_available", "Number of available nexthop groups"),
				NexthopGroupsUsed:            newCRMStatsGaugeVec("critical_resource_nexthop_groups_used", "Number of used nexthop groups"),
				SnatEntriesAvailable:         newCRMStatsGaugeVec("critical_resource_snat_entries_available", "Number of available SNAT entries"),
				SnatEntriesUsed:              newCRMStatsGaugeVec("critical_resource_snat_entries_used", "Number of used SNAT entries"),
			},
		},
		RoCEEnabled: autoreg.NewGauge(prometheus.GaugeOpts{
			Namespace:   MetricNamespace,
			Subsystem:   MetricSubsystem,
			Name:        "roce_enabled",
			Help:        "Whether the switch is running in RoCE mode",
			ConstLabels: labels,
		}),
		AgentMetrics: AgentMetrics{
			HeartbeatsTotal: autoreg.NewCounter(prometheus.CounterOpts{
				Namespace:   MetricNamespace,
				Subsystem:   MetricSubsystem,
				Name:        "agent_heartbeats_total",
				Help:        "Number of agent heartbeats",
				ConstLabels: labels,
			}),
			Generation: autoreg.NewGauge(prometheus.GaugeOpts{
				Namespace:   MetricNamespace,
				Subsystem:   MetricSubsystem,
				Name:        "agent_generation",
				Help:        "Generation of the agent K8s object",
				ConstLabels: labels,
			}),
			Version: autoreg.NewGaugeVec(prometheus.GaugeOpts{
				Namespace:   MetricNamespace,
				Subsystem:   MetricSubsystem,
				Name:        "agent_version",
				Help:        "Version of the agent binary",
				ConstLabels: labels,
			}, []string{"version"}),
			HeartbeatDuration: autoreg.NewHistogram(prometheus.HistogramOpts{
				Namespace:   MetricNamespace,
				Subsystem:   MetricSubsystem,
				Name:        "agent_heartbeat_duration_seconds",
				Help:        "Duration of agent heartbeats",
				ConstLabels: labels,
				Buckets:     []float64{3, 5, 7, 10, 15},
			}),
			ConfigApplyDuration: autoreg.NewHistogram(prometheus.HistogramOpts{
				Namespace:   MetricNamespace,
				Subsystem:   MetricSubsystem,
				Name:        "agent_config_apply_duration_seconds",
				Help:        "Duration of agent config applies",
				ConstLabels: labels,
				Buckets:     []float64{5, 10, 20, 30, 45, 60, 120, 300},
			}),
			KubeApplyDuration: autoreg.NewHistogram(prometheus.HistogramOpts{
				Namespace:   MetricNamespace,
				Subsystem:   MetricSubsystem,
				Name:        "agent_kube_apply_duration_seconds",
				Help:        "Duration of agent config from kube applies",
				ConstLabels: labels,
				Buckets:     []float64{5, 10, 20, 30, 45, 60, 120, 300},
			}),
		},
	}

	return r
}

// Gather returns the currently collected metrics, the same ones ServeMetrics reports
func (r *Registry) Gather() ([]*dto.MetricFamily, error) {
	res, err := r.reg.Gather()
	if err != nil {
		return nil, fmt.Errorf("gathering metrics: %w", err)
	}

	return res, nil
}

func (r *Registry) GetSwitchState() *agentapi.SwitchState {
	r.stateSync.RLock()
	defer r.stateSync.RUnlock()

	return r.state
}

func (r *Registry) SaveSwitchState(state *agentapi.SwitchState) {
	r.stateSync.Lock()
	defer r.stateSync.Unlock()

	r.state = state
}

var nosVersionRe = regexp.MustCompile(`^v?(\d+\.\d+\.\d+)`)

// NormalizeNOSVersion turns the version reported by the NOS into the form used for the fabric NOS versions,
// e.g. "4.5.2-Enterprise_Base" into "v4.5.2", or returns an empty string if it doesn't start with one
func NormalizeNOSVersion(ver string) string {
	m := nosVersionRe.FindStringSubmatch(ver)
	if m == nil {
		return ""
	}

	return "v" + m[1]
}

func (r *Registry) ServeMetrics(port uint16) error {
	router := chi.NewRouter()
	router.Use(middleware.Recoverer)
	router.Use(middleware.Heartbeat("/ping"))

	router.Handle("/metrics", promhttp.HandlerFor(r.reg, promhttp.HandlerOpts{
		Registry: r.reg,
		Timeout:  10 * time.Second,
	}))

	server := &http.Server{
		Handler:           router,
		Addr:              fmt.Sprintf("127.0.0.1:%d", port),
		ReadHeaderTimeout: 30 * time.Second,
	}

	return errors.Wrapf(server.ListenAndServe(), "failed to start metrics server at %s", server.Addr)
}
