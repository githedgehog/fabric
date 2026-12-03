// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package switchprofile

import (
	"go.githedgehog.com/fabric/api/meta"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
)

// Spectrum-3. It's the 64x 100G QSFP28 SN4600C, the currently orderable MSN4600 SKUs, not the 64x 200G QSFP56 SN4600.
// 64x QSFP28 (NRZ only) at up to 100G. All ports can be broken out to 2x, only the odd ports can be broken out to 4x
// and that disables the even port next to it. Max 128 ports.
// The port modes are from the Cumulus 5.19 platform definition, there is no 1G.
// Intel x86 2.2GHz quad core CPU, 8GB RAM.
var CumulusNvidiaSN4600c = wiringapi.SwitchProfile{
	Name: "nvidia-sn4600c",
	Spec: wiringapi.SwitchProfileSpec{
		DisplayName:   "NVIDIA SN4600C",
		SwitchSilicon: SiliconNVIDIASpectrum3,
		Features: wiringapi.SwitchProfileFeatures{
			Subinterfaces: true,
			ACLs:          true,
			L2VNI:         true,
			L3VNI:         true,
			RoCE:          true,
			ESLAG:         true,
			ECMPRoCEQPN:   false, // TODO verify
		},
		Notes:    "Breaking out an odd port into 4 ports disables the even port next to it.",
		NOSType:  meta.NOSTypeCumulusMlx,
		Platform: "x86_64-mlnx_msn4600C-r0",
		MaxPorts: 128,
		Ports: map[string]wiringapi.SwitchProfilePort{
			"M1":    {NOSName: "eth0", Management: true, OniePortName: "eth0"},
			"E1/1":  {NOSName: "swp1", Label: "1", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/2":  {NOSName: "swp2", Label: "2", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/3":  {NOSName: "swp3", Label: "3", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/4":  {NOSName: "swp4", Label: "4", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/5":  {NOSName: "swp5", Label: "5", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/6":  {NOSName: "swp6", Label: "6", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/7":  {NOSName: "swp7", Label: "7", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/8":  {NOSName: "swp8", Label: "8", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/9":  {NOSName: "swp9", Label: "9", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/10": {NOSName: "swp10", Label: "10", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/11": {NOSName: "swp11", Label: "11", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/12": {NOSName: "swp12", Label: "12", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/13": {NOSName: "swp13", Label: "13", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/14": {NOSName: "swp14", Label: "14", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/15": {NOSName: "swp15", Label: "15", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/16": {NOSName: "swp16", Label: "16", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/17": {NOSName: "swp17", Label: "17", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/18": {NOSName: "swp18", Label: "18", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/19": {NOSName: "swp19", Label: "19", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/20": {NOSName: "swp20", Label: "20", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/21": {NOSName: "swp21", Label: "21", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/22": {NOSName: "swp22", Label: "22", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/23": {NOSName: "swp23", Label: "23", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/24": {NOSName: "swp24", Label: "24", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/25": {NOSName: "swp25", Label: "25", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/26": {NOSName: "swp26", Label: "26", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/27": {NOSName: "swp27", Label: "27", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/28": {NOSName: "swp28", Label: "28", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/29": {NOSName: "swp29", Label: "29", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/30": {NOSName: "swp30", Label: "30", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/31": {NOSName: "swp31", Label: "31", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/32": {NOSName: "swp32", Label: "32", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/33": {NOSName: "swp33", Label: "33", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/34": {NOSName: "swp34", Label: "34", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/35": {NOSName: "swp35", Label: "35", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/36": {NOSName: "swp36", Label: "36", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/37": {NOSName: "swp37", Label: "37", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/38": {NOSName: "swp38", Label: "38", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/39": {NOSName: "swp39", Label: "39", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/40": {NOSName: "swp40", Label: "40", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/41": {NOSName: "swp41", Label: "41", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/42": {NOSName: "swp42", Label: "42", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/43": {NOSName: "swp43", Label: "43", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/44": {NOSName: "swp44", Label: "44", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/45": {NOSName: "swp45", Label: "45", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/46": {NOSName: "swp46", Label: "46", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/47": {NOSName: "swp47", Label: "47", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/48": {NOSName: "swp48", Label: "48", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/49": {NOSName: "swp49", Label: "49", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/50": {NOSName: "swp50", Label: "50", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/51": {NOSName: "swp51", Label: "51", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/52": {NOSName: "swp52", Label: "52", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/53": {NOSName: "swp53", Label: "53", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/54": {NOSName: "swp54", Label: "54", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/55": {NOSName: "swp55", Label: "55", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/56": {NOSName: "swp56", Label: "56", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/57": {NOSName: "swp57", Label: "57", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/58": {NOSName: "swp58", Label: "58", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/59": {NOSName: "swp59", Label: "59", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/60": {NOSName: "swp60", Label: "60", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/61": {NOSName: "swp61", Label: "61", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/62": {NOSName: "swp62", Label: "62", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
			"E1/63": {NOSName: "swp63", Label: "63", Profile: "QSFP28-100G" + wiringapi.OddPortProfileSuffix},
			"E1/64": {NOSName: "swp64", Label: "64", Profile: "QSFP28-100G" + wiringapi.EvenPortProfileSuffix},
		},
		PortProfiles: map[string]wiringapi.SwitchProfilePortProfile{
			"QSFP28-100G" + wiringapi.OddPortProfileSuffix: {
				Breakout: &wiringapi.SwitchProfilePortProfileBreakout{
					Default: "1x100G",
					Supported: map[string]wiringapi.SwitchProfilePortProfileBreakoutMode{
						"1x10G":  {Offsets: []string{"0"}},
						"1x25G":  {Offsets: []string{"0"}},
						"1x40G":  {Offsets: []string{"0"}},
						"1x50G":  {Offsets: []string{"0"}},
						"1x100G": {Offsets: []string{"0"}},
						"2x10G":  {Offsets: []string{"0", "1"}},
						"2x25G":  {Offsets: []string{"0", "1"}},
						"2x50G":  {Offsets: []string{"0", "1"}},
						"4x10G":  {Offsets: []string{"0", "1", "2", "3"}, DisablesPortOffsets: []string{"1"}},
						"4x25G":  {Offsets: []string{"0", "1", "2", "3"}, DisablesPortOffsets: []string{"1"}},
					},
				},
				AutoNegAllowed: true,
				AutoNegDefault: true,
			},
			"QSFP28-100G" + wiringapi.EvenPortProfileSuffix: {
				Breakout: &wiringapi.SwitchProfilePortProfileBreakout{
					Default: "1x100G",
					Supported: map[string]wiringapi.SwitchProfilePortProfileBreakoutMode{
						"1x10G":  {Offsets: []string{"0"}},
						"1x25G":  {Offsets: []string{"0"}},
						"1x40G":  {Offsets: []string{"0"}},
						"1x50G":  {Offsets: []string{"0"}},
						"1x100G": {Offsets: []string{"0"}},
						"2x10G":  {Offsets: []string{"0", "1"}},
						"2x25G":  {Offsets: []string{"0", "1"}},
						"2x50G":  {Offsets: []string{"0", "1"}},
					},
				},
				AutoNegAllowed: true,
				AutoNegDefault: true,
			},
		},
	},
}
