# Switch Catalog

The following is a list of all supported switches with their supported capabilities and configuration. Please, make sure
to use the version of documentation that matches your environment to get an up-to-date list of supported switches, their
features and port naming scheme.


| Switch | Supported Roles | Silicon | Ports |
|--------|-----------------|---------|-------|
| [Celestica DS2000 (Questone 2a)](#celestica-ds2000) | **spine**, **leaf** | Broadcom TD3-X5 2.0T | 48xSFP28-25G, 8xQSFP28-100G |
| [Celestica DS3000 (Seastone2)](#celestica-ds3000) | **spine**, **leaf** | Broadcom TD3-X7 3.2T | 32xQSFP28-100G, 1xSFP28-10G |
| [Celestica DS4000 (Silverstone2)](#celestica-ds4000) | **spine** | Broadcom TH3 | 32xQSFPDD-400G, 1xSFP28-10G |
| [Celestica DS4101 (Greystone)](#celestica-ds4101) | **spine** | Broadcom TH4G | 32xOSFP-2x400G, 2xSFP28-10G |
| [Celestica DS5000 (Moonstone)](#celestica-ds5000) | **spine**, **leaf (l3-only)** | Broadcom TH5 | 64xOSFP-800G, 2xSFP28-25G |
| [Dell S5232F-ON](#dell-s5232f-on) | **spine**, **leaf** | Broadcom TD3-X7 3.2T | 32xQSFP28-100G, 2xSFP28-10G |
| [Dell S5248F-ON](#dell-s5248f-on) | **spine**, **leaf** | Broadcom TD3-X7 3.2T | 48xSFP28-25G, 8xQSFP28-100G |
| [Dell Z9332F-ON](#dell-z9332f-on) | **spine** | Broadcom TH3 | 32xQSFPDD-400G, 2xSFP28-10G |
| [Edgecore DCS203 (AS7326-56X)](#edgecore-dcs203) | **spine**, **leaf** | Broadcom TD3-X7 2.0T | 48xSFP28-25G, 8xQSFP28-100G, 2xSFP28-10G |
| [Edgecore DCS204 (AS7726-32X)](#edgecore-dcs204) | **spine**, **leaf** | Broadcom TD3-X7 3.2T | 32xQSFP28-100G, 2xSFP28-10G |
| [Edgecore DCS240 (AS9726)](#edgecore-dcs240) | **spine**, **leaf** | Broadcom TD4-X11 | 32xQSFP56DD-400G, 2xSFP28-10G |
| [Edgecore DCS501 (AS7712-32X)](#edgecore-dcs501) | **spine** | Broadcom TH | 32xQSFP28-100G |
| [Edgecore EPS202 (AS4630-54PE)](#edgecore-eps202) | **spine**, **leaf (limited)** | Broadcom TD3-X3 | 48xRJ45-1G, 4xSFP28-25G, 2xQSFP28-100G |
| [Edgecore EPS203 (AS4630-54NPE)](#edgecore-eps203) | **leaf (limited)** | Broadcom TD3-X3 | 36xRJ45-2.5G, 12xRJ45-10G, 4xSFP28-25G, 2xQSFP28-100G |
| [NVIDIA SN2201](#nvidia-sn2201) | **spine**, **leaf** | NVIDIA Spectrum | 48xRJ45-1G, 4xQSFP28-100G |
| [NVIDIA SN2700](#nvidia-sn2700) | **spine**, **leaf** | NVIDIA Spectrum | 32xQSFP28-100G |
| [NVIDIA SN3700C](#nvidia-sn3700c) | **spine**, **leaf** | NVIDIA Spectrum-2 | 32xQSFP28-100G |
| [NVIDIA SN4600](#nvidia-sn4600) | **spine**, **leaf** | NVIDIA Spectrum-3 | 64xQSFP56-200G |
| [NVIDIA SN4600C](#nvidia-sn4600c) | **spine**, **leaf** | NVIDIA Spectrum-3 | 64xQSFP28-100G |
| [NVIDIA SN4700](#nvidia-sn4700) | **spine**, **leaf** | NVIDIA Spectrum-3 | 32xQSFPDD-400G |
| [NVIDIA SN5600](#nvidia-sn5600) | **spine**, **leaf** | NVIDIA Spectrum-4 | 64xOSFP-800G, 1xSFP28-25G |
| [NVIDIA SN5610](#nvidia-sn5610) | **spine**, **leaf** | NVIDIA Spectrum-4 | 64xOSFP-800G, 2xSFP28-25G |
| [Supermicro SSE-C4632SB](#supermicro-sse-c4632sb) | **spine**, **leaf** | Broadcom TD3-X7 3.2T | 32xQSFP28-100G, 1xSFP28-10G |
| [UfiSpace S9300](#ufispace-s9300) | **spine**, **leaf** | Broadcom TD4-X11 | 32xQSFP56DD-400G, 2xSFP28-10G |

!!! note
    - Switches with **leaf (l3-only)** role only support L3 VPC modes
    - Switches with **leaf (limited)** role does not support some leaf features


## Switch Feature Matrix

The following table shows which features are supported by each switch profile:

| Switch Profile | Subinterfaces | ACLs | L2VNI | L3VNI | RoCE | ESLAG | QPN | PortLocator |
|---|:---:|:---:|:---:|:---:|:---:|:---:|:---:|:---:|
| [Celestica DS2000 (Questone 2a)](#celestica-ds2000) | :material-check: | :material-check: | :material-check: | :material-check: | :material-close: | :material-check: | :material-close: | :material-check: |
| [Celestica DS3000 (Seastone2)](#celestica-ds3000) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-close: | :material-check: |
| [Celestica DS4000 (Silverstone2)](#celestica-ds4000) | :material-close: | :material-check: | :material-close: | :material-close: | :material-check: | :material-close: | :material-close: | :material-check: |
| [Celestica DS4101 (Greystone)](#celestica-ds4101) | :material-close: | :material-check: | :material-close: | :material-close: | :material-check: | :material-close: | :material-check: | :material-check: |
| [Celestica DS5000 (Moonstone)](#celestica-ds5000) | :material-check: | :material-check: | :material-close: | :material-check: | :material-check: | :material-close: | :material-check: | :material-check: |
| [Cumulus VX](#cumulus-vx) | :material-check: | :material-close: | :material-check: | :material-check: | :material-check: | :material-check: | N/A | :material-close: |
| [Dell S5232F-ON](#dell-s5232f-on) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-close: | :material-check: |
| [Dell S5248F-ON](#dell-s5248f-on) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-close: | :material-check: |
| [Dell Z9332F-ON](#dell-z9332f-on) | :material-close: | :material-check: | :material-close: | :material-close: | :material-check: | :material-close: | :material-close: | :material-check: |
| [Edgecore DCS203 (AS7326-56X)](#edgecore-dcs203) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-close: | :material-check: |
| [Edgecore DCS204 (AS7726-32X)](#edgecore-dcs204) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-close: | :material-close: |
| [Edgecore DCS240 (AS9726)](#edgecore-dcs240) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: |
| [Edgecore DCS501 (AS7712-32X)](#edgecore-dcs501) | :material-close: | :material-check: | :material-close: | :material-close: | :material-close: | :material-close: | :material-close: | :material-close: |
| [Edgecore EPS202 (AS4630-54PE)](#edgecore-eps202) | :material-close: | :material-check: | :material-check: | :material-check: | :material-close: | :material-check: | :material-close: | :material-check: |
| [Edgecore EPS203 (AS4630-54NPE)](#edgecore-eps203) | :material-close: | :material-check: | :material-check: | :material-check: | :material-close: | :material-check: | :material-close: | :material-check: |
| [NVIDIA SN2201](#nvidia-sn2201) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-close: | N/A | :material-close: |
| [NVIDIA SN2700](#nvidia-sn2700) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-close: | N/A | :material-close: |
| [NVIDIA SN3700C](#nvidia-sn3700c) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | N/A | :material-close: |
| [NVIDIA SN4600](#nvidia-sn4600) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | N/A | :material-close: |
| [NVIDIA SN4600C](#nvidia-sn4600c) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | N/A | :material-close: |
| [NVIDIA SN4700](#nvidia-sn4700) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | N/A | :material-close: |
| [NVIDIA SN5600](#nvidia-sn5600) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | N/A | :material-close: |
| [NVIDIA SN5610](#nvidia-sn5610) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | N/A | :material-close: |
| [Supermicro SSE-C4632SB](#supermicro-sse-c4632sb) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-close: | :material-check: |
| [UfiSpace S9300](#ufispace-s9300) | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: | :material-check: |
| [Virtual Switch](#virtual-switch) | :material-check: | :material-close: | :material-check: | :material-check: | :material-check: | :material-check: | :material-close: | :material-close: |




## Pipeline Configuration

Some switches use hardware pipelines to organize ports. Each pipeline has a maximum number of logical ports it can support. When using port breakout modes, the total number of logical ports (after breakout) within a pipeline cannot exceed the pipeline's max ports limit. For example, with MaxPorts=18, a pipeline with 4 physical ports cannot break out all 4 to 8x100G (requiring 32 ports total).

## Celestica DS2000

Profile Name (to use in switch object `.spec.profile`): **celestica-ds2000**

Other names: Celestica Questone 2a

**Supported roles**: **spine**, **leaf**

Switch Silicon: **Broadcom TD3-X5 2.0T**

Ports Summary: **48xSFP28-25G, 8xQSFP28-100G**

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: false
- ESLAG: true
- ECMP RoCE QPN hashing: false

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Direct |  | 25G | 1G, 10G, 25G |
| E1/2 | 2 | Direct |  | 25G | 1G, 10G, 25G |
| E1/3 | 3 | Direct |  | 25G | 1G, 10G, 25G |
| E1/4 | 4 | Direct |  | 25G | 1G, 10G, 25G |
| E1/5 | 5 | Direct |  | 25G | 1G, 10G, 25G |
| E1/6 | 6 | Direct |  | 25G | 1G, 10G, 25G |
| E1/7 | 7 | Direct |  | 25G | 1G, 10G, 25G |
| E1/8 | 8 | Direct |  | 25G | 1G, 10G, 25G |
| E1/9 | 9 | Direct |  | 25G | 1G, 10G, 25G |
| E1/10 | 10 | Direct |  | 25G | 1G, 10G, 25G |
| E1/11 | 11 | Direct |  | 25G | 1G, 10G, 25G |
| E1/12 | 12 | Direct |  | 25G | 1G, 10G, 25G |
| E1/13 | 13 | Direct |  | 25G | 1G, 10G, 25G |
| E1/14 | 14 | Direct |  | 25G | 1G, 10G, 25G |
| E1/15 | 15 | Direct |  | 25G | 1G, 10G, 25G |
| E1/16 | 16 | Direct |  | 25G | 1G, 10G, 25G |
| E1/17 | 17 | Direct |  | 25G | 1G, 10G, 25G |
| E1/18 | 18 | Direct |  | 25G | 1G, 10G, 25G |
| E1/19 | 19 | Direct |  | 25G | 1G, 10G, 25G |
| E1/20 | 20 | Direct |  | 25G | 1G, 10G, 25G |
| E1/21 | 21 | Direct |  | 25G | 1G, 10G, 25G |
| E1/22 | 22 | Direct |  | 25G | 1G, 10G, 25G |
| E1/23 | 23 | Direct |  | 25G | 1G, 10G, 25G |
| E1/24 | 24 | Direct |  | 25G | 1G, 10G, 25G |
| E1/25 | 25 | Direct |  | 25G | 1G, 10G, 25G |
| E1/26 | 26 | Direct |  | 25G | 1G, 10G, 25G |
| E1/27 | 27 | Direct |  | 25G | 1G, 10G, 25G |
| E1/28 | 28 | Direct |  | 25G | 1G, 10G, 25G |
| E1/29 | 29 | Direct |  | 25G | 1G, 10G, 25G |
| E1/30 | 30 | Direct |  | 25G | 1G, 10G, 25G |
| E1/31 | 31 | Direct |  | 25G | 1G, 10G, 25G |
| E1/32 | 32 | Direct |  | 25G | 1G, 10G, 25G |
| E1/33 | 33 | Direct |  | 25G | 1G, 10G, 25G |
| E1/34 | 34 | Direct |  | 25G | 1G, 10G, 25G |
| E1/35 | 35 | Direct |  | 25G | 1G, 10G, 25G |
| E1/36 | 36 | Direct |  | 25G | 1G, 10G, 25G |
| E1/37 | 37 | Direct |  | 25G | 1G, 10G, 25G |
| E1/38 | 38 | Direct |  | 25G | 1G, 10G, 25G |
| E1/39 | 39 | Direct |  | 25G | 1G, 10G, 25G |
| E1/40 | 40 | Direct |  | 25G | 1G, 10G, 25G |
| E1/41 | 41 | Direct |  | 25G | 1G, 10G, 25G |
| E1/42 | 42 | Direct |  | 25G | 1G, 10G, 25G |
| E1/43 | 43 | Direct |  | 25G | 1G, 10G, 25G |
| E1/44 | 44 | Direct |  | 25G | 1G, 10G, 25G |
| E1/45 | 45 | Direct |  | 25G | 1G, 10G, 25G |
| E1/46 | 46 | Direct |  | 25G | 1G, 10G, 25G |
| E1/47 | 47 | Direct |  | 25G | 1G, 10G, 25G |
| E1/48 | 48 | Direct |  | 25G | 1G, 10G, 25G |
| E1/49 | 49 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/50 | 50 | Direct |  | 100G | 40G, 100G |
| E1/51 | 51 | Direct |  | 100G | 40G, 100G |
| E1/52 | 52 | Direct |  | 100G | 40G, 100G |
| E1/53 | 53 | Direct |  | 100G | 40G, 100G |
| E1/54 | 54 | Direct |  | 100G | 40G, 100G |
| E1/55 | 55 | Direct |  | 100G | 40G, 100G |
| E1/56 | 56 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |


## Celestica DS3000

Profile Name (to use in switch object `.spec.profile`): **celestica-ds3000**

Other names: Celestica Seastone2

**Supported roles**: **spine**, **leaf**

Switch Silicon: **Broadcom TD3-X7 3.2T**

Ports Summary: **32xQSFP28-100G, 1xSFP28-10G**

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: false

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/2 | 2 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/3 | 3 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/4 | 4 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/5 | 5 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/6 | 6 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/7 | 7 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/8 | 8 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/9 | 9 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/10 | 10 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/11 | 11 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/12 | 12 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/13 | 13 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/14 | 14 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/15 | 15 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/16 | 16 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/17 | 17 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/18 | 18 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/19 | 19 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/20 | 20 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/21 | 21 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/22 | 22 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/23 | 23 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/24 | 24 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/25 | 25 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/26 | 26 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/27 | 27 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/28 | 28 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/29 | 29 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/30 | 30 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/31 | 31 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/32 | 32 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/33 | 33 | Direct |  | 10G | 1G, 10G |


## Celestica DS4000

Profile Name (to use in switch object `.spec.profile`): **celestica-ds4000**

Other names: Celestica Silverstone2

**Supported roles**: **spine**

Switch Silicon: **Broadcom TH3**

Ports Summary: **32xQSFPDD-400G, 1xSFP28-10G**

**Supported features:**

- Subinterfaces: false
- ACLs: true
- L2VNI: false
- L3VNI: false
- RoCE: true
- ESLAG: false
- ECMP RoCE QPN hashing: false

**Hardware Resources:**

- Maximum ports supported: **144**
- Number of pipelines: **8**

**Pipelines:**

| Pipeline | Max Ports | Front Panel Ports |
|----------|-----------|-------------------|
| 1 | 18 | 1, 2, 3, 4 |
| 2 | 18 | 5, 6, 7, 8 |
| 3 | 18 | 9, 10, 11, 12 |
| 4 | 18 | 13, 14, 15, 16 |
| 5 | 18 | 17, 18, 19, 20 |
| 6 | 18 | 21, 22, 23, 24 |
| 7 | 18 | 25, 26, 27, 28 |
| 8 | 18 | 29, 30, 31, 32 |

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/2 | 2 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/3 | 3 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/4 | 4 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/5 | 5 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/6 | 6 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/7 | 7 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/8 | 8 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/9 | 9 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/10 | 10 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/11 | 11 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/12 | 12 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/13 | 13 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/14 | 14 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/15 | 15 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/16 | 16 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/17 | 17 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/18 | 18 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/19 | 19 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/20 | 20 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/21 | 21 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/22 | 22 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/23 | 23 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/24 | 24 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/25 | 25 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/26 | 26 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/27 | 27 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/28 | 28 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/29 | 29 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/30 | 30 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/31 | 31 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/32 | 32 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/33 | 33 | Direct |  | 10G | 1G, 10G |


## Celestica DS4101

Profile Name (to use in switch object `.spec.profile`): **celestica-ds4101**

Other names: Celestica Greystone

**Supported roles**: **spine**

Switch Silicon: **Broadcom TH4G**

Ports Summary: **32xOSFP-2x400G, 2xSFP28-10G**

**Supported features:**

- Subinterfaces: false
- ACLs: true
- L2VNI: false
- L3VNI: false
- RoCE: true
- ESLAG: false
- ECMP RoCE QPN hashing: true

**Hardware Resources:**

- Maximum ports supported: **272**
- Number of pipelines: **16**

**Pipelines:**

| Pipeline | Max Ports | Front Panel Ports |
|----------|-----------|-------------------|
| 1 | 16 | 1, 2 |
| 2 | 16 | 3, 4 |
| 3 | 16 | 5, 6 |
| 4 | 16 | 7, 8 |
| 5 | 16 | 9, 10 |
| 6 | 16 | 11, 12 |
| 7 | 16 | 13, 14 |
| 8 | 16 | 15, 16 |
| 9 | 16 | 17, 18 |
| 10 | 16 | 19, 20 |
| 11 | 16 | 21, 22 |
| 12 | 16 | 23, 24 |
| 13 | 16 | 25, 26 |
| 14 | 16 | 27, 28 |
| 15 | 16 | 29, 30 |
| 16 | 16 | 31, 32 |

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/2 | 2 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/3 | 3 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/4 | 4 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/5 | 5 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/6 | 6 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/7 | 7 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/8 | 8 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/9 | 9 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/10 | 10 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/11 | 11 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/12 | 12 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/13 | 13 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/14 | 14 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/15 | 15 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/16 | 16 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/17 | 17 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/18 | 18 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/19 | 19 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/20 | 20 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/21 | 21 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/22 | 22 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/23 | 23 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/24 | 24 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/25 | 25 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/26 | 26 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/27 | 27 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/28 | 28 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/29 | 29 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/30 | 30 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/31 | 31 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/32 | 32 | Breakout |  | 2x400G | 1x100G, 1x200G, 1x400G, 2x100G, 2x200G, 2x400G, 2x40G, 4x100G, 4x200G, 4x50G, 8x100G, 8x10G, 8x25G, 8x50G |
| E1/33 | M1 | Direct |  | 10G | 1G, 10G |
| E1/34 | M2 | Direct |  | 10G | 1G, 10G |


## Celestica DS5000

Profile Name (to use in switch object `.spec.profile`): **celestica-ds5000**

Other names: Celestica Moonstone

**Supported roles**: **spine**, **leaf (l3-only)**

Switch Silicon: **Broadcom TH5**

Ports Summary: **64xOSFP-800G, 2xSFP28-25G**

Notes: Doesn't support non-L3 VPC modes due to the lack of L2VNI support.

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: false
- L3VNI: true
- RoCE: true
- ESLAG: false
- ECMP RoCE QPN hashing: true

**Hardware Resources:**

- Maximum ports supported: **320**
- Number of pipelines: **32**

**Pipelines:**

| Pipeline | Max Ports | Front Panel Ports |
|----------|-----------|-------------------|
| 1 | 10 | 1, 4 |
| 2 | 10 | 2, 3 |
| 3 | 10 | 5, 8 |
| 4 | 10 | 6, 7 |
| 5 | 10 | 9, 12 |
| 6 | 10 | 10, 11 |
| 7 | 10 | 13, 16 |
| 8 | 10 | 14, 15 |
| 9 | 10 | 17, 20 |
| 10 | 10 | 18, 19 |
| 11 | 10 | 21, 24 |
| 12 | 10 | 22, 23 |
| 13 | 10 | 25, 28 |
| 14 | 10 | 26, 27 |
| 15 | 10 | 29, 32 |
| 16 | 10 | 30, 31 |
| 17 | 10 | 33, 36 |
| 18 | 10 | 34, 35 |
| 19 | 10 | 37, 40 |
| 20 | 10 | 38, 39 |
| 21 | 10 | 41, 44 |
| 22 | 10 | 42, 43 |
| 23 | 10 | 45, 48 |
| 24 | 10 | 46, 47 |
| 25 | 10 | 49, 52 |
| 26 | 10 | 50, 51 |
| 27 | 10 | 53, 56 |
| 28 | 10 | 54, 55 |
| 29 | 10 | 57, 60 |
| 30 | 10 | 58, 59 |
| 31 | 10 | 61, 64 |
| 32 | 10 | 62, 63 |

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/2 | 2 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/3 | 3 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/4 | 4 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/5 | 5 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/6 | 6 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/7 | 7 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/8 | 8 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/9 | 9 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/10 | 10 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/11 | 11 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/12 | 12 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/13 | 13 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/14 | 14 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/15 | 15 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/16 | 16 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/17 | 17 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/18 | 18 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/19 | 19 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/20 | 20 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/21 | 21 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/22 | 22 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/23 | 23 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/24 | 24 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/25 | 25 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/26 | 26 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/27 | 27 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/28 | 28 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/29 | 29 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/30 | 30 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/31 | 31 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/32 | 32 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/33 | 33 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/34 | 34 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/35 | 35 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/36 | 36 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/37 | 37 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/38 | 38 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/39 | 39 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/40 | 40 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/41 | 41 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/42 | 42 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/43 | 43 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/44 | 44 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/45 | 45 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/46 | 46 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/47 | 47 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/48 | 48 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/49 | 49 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/50 | 50 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/51 | 51 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/52 | 52 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/53 | 53 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/54 | 54 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/55 | 55 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/56 | 56 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/57 | 57 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/58 | 58 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/59 | 59 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/60 | 60 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/61 | 61 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/62 | 62 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/63 | 63 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/64 | 64 | Breakout |  | 1x800G | 1x100G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x400G, 2x50G, 4x100G, 4x200G, 8x100G |
| E1/65 | 65 | Direct |  | 25G | 1G, 10G, 25G |
| E1/66 | 66 | Direct |  | 25G | 1G, 10G, 25G |


## Cumulus VX

Profile Name (to use in switch object `.spec.profile`): **cumulus-vx**

This is a virtual switch profile. It's for testing/demo purpose only with limited features and performance.

**Supported roles**: **spine**, **leaf**

Switch Silicon: **vs**

Ports Summary: **64xSFP28-10G**

**Supported features:**

- Subinterfaces: true
- ACLs: false
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: N/A

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Direct |  | 10G | 1G, 10G |
| E1/2 | 2 | Direct |  | 10G | 1G, 10G |
| E1/3 | 3 | Direct |  | 10G | 1G, 10G |
| E1/4 | 4 | Direct |  | 10G | 1G, 10G |
| E1/5 | 5 | Direct |  | 10G | 1G, 10G |
| E1/6 | 6 | Direct |  | 10G | 1G, 10G |
| E1/7 | 7 | Direct |  | 10G | 1G, 10G |
| E1/8 | 8 | Direct |  | 10G | 1G, 10G |
| E1/9 | 9 | Direct |  | 10G | 1G, 10G |
| E1/10 | 10 | Direct |  | 10G | 1G, 10G |
| E1/11 | 11 | Direct |  | 10G | 1G, 10G |
| E1/12 | 12 | Direct |  | 10G | 1G, 10G |
| E1/13 | 13 | Direct |  | 10G | 1G, 10G |
| E1/14 | 14 | Direct |  | 10G | 1G, 10G |
| E1/15 | 15 | Direct |  | 10G | 1G, 10G |
| E1/16 | 16 | Direct |  | 10G | 1G, 10G |
| E1/17 | 17 | Direct |  | 10G | 1G, 10G |
| E1/18 | 18 | Direct |  | 10G | 1G, 10G |
| E1/19 | 19 | Direct |  | 10G | 1G, 10G |
| E1/20 | 20 | Direct |  | 10G | 1G, 10G |
| E1/21 | 21 | Direct |  | 10G | 1G, 10G |
| E1/22 | 22 | Direct |  | 10G | 1G, 10G |
| E1/23 | 23 | Direct |  | 10G | 1G, 10G |
| E1/24 | 24 | Direct |  | 10G | 1G, 10G |
| E1/25 | 25 | Direct |  | 10G | 1G, 10G |
| E1/26 | 26 | Direct |  | 10G | 1G, 10G |
| E1/27 | 27 | Direct |  | 10G | 1G, 10G |
| E1/28 | 28 | Direct |  | 10G | 1G, 10G |
| E1/29 | 29 | Direct |  | 10G | 1G, 10G |
| E1/30 | 30 | Direct |  | 10G | 1G, 10G |
| E1/31 | 31 | Direct |  | 10G | 1G, 10G |
| E1/32 | 32 | Direct |  | 10G | 1G, 10G |
| E1/33 | 33 | Direct |  | 10G | 1G, 10G |
| E1/34 | 34 | Direct |  | 10G | 1G, 10G |
| E1/35 | 35 | Direct |  | 10G | 1G, 10G |
| E1/36 | 36 | Direct |  | 10G | 1G, 10G |
| E1/37 | 37 | Direct |  | 10G | 1G, 10G |
| E1/38 | 38 | Direct |  | 10G | 1G, 10G |
| E1/39 | 39 | Direct |  | 10G | 1G, 10G |
| E1/40 | 40 | Direct |  | 10G | 1G, 10G |
| E1/41 | 41 | Direct |  | 10G | 1G, 10G |
| E1/42 | 42 | Direct |  | 10G | 1G, 10G |
| E1/43 | 43 | Direct |  | 10G | 1G, 10G |
| E1/44 | 44 | Direct |  | 10G | 1G, 10G |
| E1/45 | 45 | Direct |  | 10G | 1G, 10G |
| E1/46 | 46 | Direct |  | 10G | 1G, 10G |
| E1/47 | 47 | Direct |  | 10G | 1G, 10G |
| E1/48 | 48 | Direct |  | 10G | 1G, 10G |
| E1/49 | 49 | Direct |  | 10G | 1G, 10G |
| E1/50 | 50 | Direct |  | 10G | 1G, 10G |
| E1/51 | 51 | Direct |  | 10G | 1G, 10G |
| E1/52 | 52 | Direct |  | 10G | 1G, 10G |
| E1/53 | 53 | Direct |  | 10G | 1G, 10G |
| E1/54 | 54 | Direct |  | 10G | 1G, 10G |
| E1/55 | 55 | Direct |  | 10G | 1G, 10G |
| E1/56 | 56 | Direct |  | 10G | 1G, 10G |
| E1/57 | 57 | Direct |  | 10G | 1G, 10G |
| E1/58 | 58 | Direct |  | 10G | 1G, 10G |
| E1/59 | 59 | Direct |  | 10G | 1G, 10G |
| E1/60 | 60 | Direct |  | 10G | 1G, 10G |
| E1/61 | 61 | Direct |  | 10G | 1G, 10G |
| E1/62 | 62 | Direct |  | 10G | 1G, 10G |
| E1/63 | 63 | Direct |  | 10G | 1G, 10G |
| E1/64 | 64 | Direct |  | 10G | 1G, 10G |


## Dell S5232F-ON

Profile Name (to use in switch object `.spec.profile`): **dell-s5232f-on**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **Broadcom TD3-X7 3.2T**

Ports Summary: **32xQSFP28-100G, 2xSFP28-10G**

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: false

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/2 | 2 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/3 | 3 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/4 | 4 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/5 | 5 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/6 | 6 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/7 | 7 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/8 | 8 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/9 | 9 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/10 | 10 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/11 | 11 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/12 | 12 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/13 | 13 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/14 | 14 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/15 | 15 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/16 | 16 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/17 | 17 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/18 | 18 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/19 | 19 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/20 | 20 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/21 | 21 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/22 | 22 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/23 | 23 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/24 | 24 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/25 | 25 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/26 | 26 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/27 | 27 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/28 | 28 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/29 | 29 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/30 | 30 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/31 | 31 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/32 | 32 | Direct |  | 100G | 40G, 100G |
| E1/33 | 33 | Direct |  | 10G | 1G, 10G |
| E1/34 | 34 | Direct |  | 10G | 1G, 10G |


## Dell S5248F-ON

Profile Name (to use in switch object `.spec.profile`): **dell-s5248f-on**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **Broadcom TD3-X7 3.2T**

Ports Summary: **48xSFP28-25G, 8xQSFP28-100G**

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: false

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Port Group | 1 | 25G | 10G, 25G |
| E1/2 | 2 | Port Group | 1 | 25G | 10G, 25G |
| E1/3 | 3 | Port Group | 1 | 25G | 10G, 25G |
| E1/4 | 4 | Port Group | 1 | 25G | 10G, 25G |
| E1/5 | 5 | Port Group | 2 | 25G | 10G, 25G |
| E1/6 | 6 | Port Group | 2 | 25G | 10G, 25G |
| E1/7 | 7 | Port Group | 2 | 25G | 10G, 25G |
| E1/8 | 8 | Port Group | 2 | 25G | 10G, 25G |
| E1/9 | 9 | Port Group | 3 | 25G | 10G, 25G |
| E1/10 | 10 | Port Group | 3 | 25G | 10G, 25G |
| E1/11 | 11 | Port Group | 3 | 25G | 10G, 25G |
| E1/12 | 12 | Port Group | 3 | 25G | 10G, 25G |
| E1/13 | 13 | Port Group | 4 | 25G | 10G, 25G |
| E1/14 | 14 | Port Group | 4 | 25G | 10G, 25G |
| E1/15 | 15 | Port Group | 4 | 25G | 10G, 25G |
| E1/16 | 16 | Port Group | 4 | 25G | 10G, 25G |
| E1/17 | 17 | Port Group | 5 | 25G | 10G, 25G |
| E1/18 | 18 | Port Group | 5 | 25G | 10G, 25G |
| E1/19 | 19 | Port Group | 5 | 25G | 10G, 25G |
| E1/20 | 20 | Port Group | 5 | 25G | 10G, 25G |
| E1/21 | 21 | Port Group | 6 | 25G | 10G, 25G |
| E1/22 | 22 | Port Group | 6 | 25G | 10G, 25G |
| E1/23 | 23 | Port Group | 6 | 25G | 10G, 25G |
| E1/24 | 24 | Port Group | 6 | 25G | 10G, 25G |
| E1/25 | 25 | Port Group | 7 | 25G | 10G, 25G |
| E1/26 | 26 | Port Group | 7 | 25G | 10G, 25G |
| E1/27 | 27 | Port Group | 7 | 25G | 10G, 25G |
| E1/28 | 28 | Port Group | 7 | 25G | 10G, 25G |
| E1/29 | 29 | Port Group | 8 | 25G | 10G, 25G |
| E1/30 | 30 | Port Group | 8 | 25G | 10G, 25G |
| E1/31 | 31 | Port Group | 8 | 25G | 10G, 25G |
| E1/32 | 32 | Port Group | 8 | 25G | 10G, 25G |
| E1/33 | 33 | Port Group | 9 | 25G | 10G, 25G |
| E1/34 | 34 | Port Group | 9 | 25G | 10G, 25G |
| E1/35 | 35 | Port Group | 9 | 25G | 10G, 25G |
| E1/36 | 36 | Port Group | 9 | 25G | 10G, 25G |
| E1/37 | 37 | Port Group | 10 | 25G | 10G, 25G |
| E1/38 | 38 | Port Group | 10 | 25G | 10G, 25G |
| E1/39 | 39 | Port Group | 10 | 25G | 10G, 25G |
| E1/40 | 40 | Port Group | 10 | 25G | 10G, 25G |
| E1/41 | 41 | Port Group | 11 | 25G | 10G, 25G |
| E1/42 | 42 | Port Group | 11 | 25G | 10G, 25G |
| E1/43 | 43 | Port Group | 11 | 25G | 10G, 25G |
| E1/44 | 44 | Port Group | 11 | 25G | 10G, 25G |
| E1/45 | 45 | Port Group | 12 | 25G | 10G, 25G |
| E1/46 | 46 | Port Group | 12 | 25G | 10G, 25G |
| E1/47 | 47 | Port Group | 12 | 25G | 10G, 25G |
| E1/48 | 48 | Port Group | 12 | 25G | 10G, 25G |
| E1/49 | 49 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/50 | 50 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/51 | 51 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/52 | 52 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/53 | 53 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/54 | 54 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/55 | 55 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/56 | 56 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |


## Dell Z9332F-ON

Profile Name (to use in switch object `.spec.profile`): **dell-z9332f-on**

**Supported roles**: **spine**

Switch Silicon: **Broadcom TH3**

Ports Summary: **32xQSFPDD-400G, 2xSFP28-10G**

**Supported features:**

- Subinterfaces: false
- ACLs: true
- L2VNI: false
- L3VNI: false
- RoCE: true
- ESLAG: false
- ECMP RoCE QPN hashing: false

**Hardware Resources:**

- Maximum ports supported: **144**
- Number of pipelines: **8**

**Pipelines:**

| Pipeline | Max Ports | Front Panel Ports |
|----------|-----------|-------------------|
| 1 | 18 | 1, 2, 3, 4 |
| 2 | 18 | 5, 6, 7, 8 |
| 3 | 18 | 9, 10, 11, 12 |
| 4 | 18 | 13, 14, 15, 16 |
| 5 | 18 | 17, 18, 19, 20 |
| 6 | 18 | 21, 22, 23, 24 |
| 7 | 18 | 25, 26, 27, 28 |
| 8 | 18 | 29, 30, 31, 32 |

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/2 | 2 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/3 | 3 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/4 | 4 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/5 | 5 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/6 | 6 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/7 | 7 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/8 | 8 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/9 | 9 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/10 | 10 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/11 | 11 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/12 | 12 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/13 | 13 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/14 | 14 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/15 | 15 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/16 | 16 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/17 | 17 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/18 | 18 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/19 | 19 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/20 | 20 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/21 | 21 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/22 | 22 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/23 | 23 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/24 | 24 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/25 | 25 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/26 | 26 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/27 | 27 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/28 | 28 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/29 | 29 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/30 | 30 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/31 | 31 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/32 | 32 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 4x100G, 4x10G, 4x25G, 8x10G, 8x25G, 8x50G |
| E1/33 | M1 | Direct |  | 10G | 1G, 10G |
| E1/34 | M2 | Direct |  | 10G | 1G, 10G |


## Edgecore DCS203

Profile Name (to use in switch object `.spec.profile`): **edgecore-dcs203**

Other names: Edgecore AS7326-56X

**Supported roles**: **spine**, **leaf**

Switch Silicon: **Broadcom TD3-X7 2.0T**

Ports Summary: **48xSFP28-25G, 8xQSFP28-100G, 2xSFP28-10G**

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: false

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Port Group | 1 | 25G | 10G, 25G |
| E1/2 | 2 | Port Group | 1 | 25G | 10G, 25G |
| E1/3 | 3 | Port Group | 1 | 25G | 10G, 25G |
| E1/4 | 4 | Port Group | 1 | 25G | 10G, 25G |
| E1/5 | 5 | Port Group | 1 | 25G | 10G, 25G |
| E1/6 | 6 | Port Group | 1 | 25G | 10G, 25G |
| E1/7 | 7 | Port Group | 1 | 25G | 10G, 25G |
| E1/8 | 8 | Port Group | 1 | 25G | 10G, 25G |
| E1/9 | 9 | Port Group | 1 | 25G | 10G, 25G |
| E1/10 | 10 | Port Group | 1 | 25G | 10G, 25G |
| E1/11 | 11 | Port Group | 1 | 25G | 10G, 25G |
| E1/12 | 12 | Port Group | 1 | 25G | 10G, 25G |
| E1/13 | 13 | Port Group | 2 | 25G | 10G, 25G |
| E1/14 | 14 | Port Group | 2 | 25G | 10G, 25G |
| E1/15 | 15 | Port Group | 2 | 25G | 10G, 25G |
| E1/16 | 16 | Port Group | 2 | 25G | 10G, 25G |
| E1/17 | 17 | Port Group | 2 | 25G | 10G, 25G |
| E1/18 | 18 | Port Group | 2 | 25G | 10G, 25G |
| E1/19 | 19 | Port Group | 2 | 25G | 10G, 25G |
| E1/20 | 20 | Port Group | 2 | 25G | 10G, 25G |
| E1/21 | 21 | Port Group | 2 | 25G | 10G, 25G |
| E1/22 | 22 | Port Group | 2 | 25G | 10G, 25G |
| E1/23 | 23 | Port Group | 2 | 25G | 10G, 25G |
| E1/24 | 24 | Port Group | 2 | 25G | 10G, 25G |
| E1/25 | 25 | Port Group | 3 | 25G | 10G, 25G |
| E1/26 | 26 | Port Group | 3 | 25G | 10G, 25G |
| E1/27 | 27 | Port Group | 3 | 25G | 10G, 25G |
| E1/28 | 28 | Port Group | 3 | 25G | 10G, 25G |
| E1/29 | 29 | Port Group | 3 | 25G | 10G, 25G |
| E1/30 | 30 | Port Group | 3 | 25G | 10G, 25G |
| E1/31 | 31 | Port Group | 3 | 25G | 10G, 25G |
| E1/32 | 32 | Port Group | 3 | 25G | 10G, 25G |
| E1/33 | 33 | Port Group | 3 | 25G | 10G, 25G |
| E1/34 | 34 | Port Group | 3 | 25G | 10G, 25G |
| E1/35 | 35 | Port Group | 3 | 25G | 10G, 25G |
| E1/36 | 36 | Port Group | 3 | 25G | 10G, 25G |
| E1/37 | 37 | Port Group | 4 | 25G | 10G, 25G |
| E1/38 | 38 | Port Group | 4 | 25G | 10G, 25G |
| E1/39 | 39 | Port Group | 4 | 25G | 10G, 25G |
| E1/40 | 40 | Port Group | 4 | 25G | 10G, 25G |
| E1/41 | 41 | Port Group | 4 | 25G | 10G, 25G |
| E1/42 | 42 | Port Group | 4 | 25G | 10G, 25G |
| E1/43 | 43 | Port Group | 4 | 25G | 10G, 25G |
| E1/44 | 44 | Port Group | 4 | 25G | 10G, 25G |
| E1/45 | 45 | Port Group | 4 | 25G | 10G, 25G |
| E1/46 | 46 | Port Group | 4 | 25G | 10G, 25G |
| E1/47 | 47 | Port Group | 4 | 25G | 10G, 25G |
| E1/48 | 48 | Port Group | 4 | 25G | 10G, 25G |
| E1/49 | 49 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/50 | 50 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/51 | 51 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/52 | 52 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/53 | 53 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/54 | 54 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/55 | 55 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/56 | 56 | Direct |  | 100G | 40G, 100G |
| E1/57 | 57 | Direct |  | 10G | 1G, 10G |
| E1/58 | 58 | Direct |  | 10G | 1G, 10G |


## Edgecore DCS204

Profile Name (to use in switch object `.spec.profile`): **edgecore-dcs204**

Other names: Edgecore AS7726-32X

**Supported roles**: **spine**, **leaf**

Switch Silicon: **Broadcom TD3-X7 3.2T**

Ports Summary: **32xQSFP28-100G, 2xSFP28-10G**

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: false

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/2 | 2 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/3 | 3 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/4 | 4 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/5 | 5 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/6 | 6 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/7 | 7 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/8 | 8 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/9 | 9 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/10 | 10 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/11 | 11 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/12 | 12 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/13 | 13 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/14 | 14 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/15 | 15 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/16 | 16 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/17 | 17 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/18 | 18 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/19 | 19 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/20 | 20 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/21 | 21 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/22 | 22 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/23 | 23 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/24 | 24 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/25 | 25 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/26 | 26 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/27 | 27 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/28 | 28 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/29 | 29 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/30 | 30 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/31 | 31 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/32 | 32 | Direct |  | 100G | 40G, 100G |
| E1/33 | 33 | Direct |  | 10G | 1G, 10G |
| E1/34 | 34 | Direct |  | 10G | 1G, 10G |


## Edgecore DCS240

Profile Name (to use in switch object `.spec.profile`): **edgecore-dcs240**

Other names: Edgecore AS9726

**Supported roles**: **spine**, **leaf**

Switch Silicon: **Broadcom TD4-X11**

Ports Summary: **32xQSFP56DD-400G, 2xSFP28-10G**

Notes: Upper 16 ports supply maximum of 24W, lower 16 ports supply maximum of 14W.

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: true

**Hardware Resources:**

- Number of pipelines: **8**

**Pipelines:**

| Pipeline | Max Ports | Front Panel Ports |
|----------|-----------|-------------------|
| 1 | 18 | 1, 2, 3, 4 |
| 2 | 18 | 5, 6, 7, 8 |
| 3 | 18 | 9, 10, 11, 12 |
| 4 | 18 | 13, 14, 15, 16 |
| 5 | 18 | 17, 18, 19, 20 |
| 6 | 18 | 21, 22, 23, 24 |
| 7 | 18 | 25, 26, 27, 28 |
| 8 | 18 | 29, 30, 31, 32 |

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/2 | 2 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/3 | 3 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/4 | 4 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/5 | 5 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/6 | 6 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/7 | 7 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/8 | 8 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/9 | 9 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/10 | 10 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/11 | 11 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/12 | 12 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/13 | 13 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/14 | 14 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/15 | 15 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/16 | 16 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/17 | 17 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/18 | 18 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/19 | 19 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/20 | 20 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/21 | 21 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/22 | 22 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/23 | 23 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/24 | 24 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/25 | 25 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/26 | 26 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/27 | 27 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/28 | 28 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/29 | 29 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/30 | 30 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/31 | 31 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/32 | 32 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/33 | 33 | Direct |  | 10G | 1G, 10G |
| E1/34 | 34 | Direct |  | 10G | 1G, 10G |


## Edgecore DCS501

Profile Name (to use in switch object `.spec.profile`): **edgecore-dcs501**

Other names: Edgecore AS7712-32X

**Supported roles**: **spine**

Switch Silicon: **Broadcom TH**

Ports Summary: **32xQSFP28-100G**

**Supported features:**

- Subinterfaces: false
- ACLs: true
- L2VNI: false
- L3VNI: false
- RoCE: false
- ESLAG: false
- ECMP RoCE QPN hashing: false

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/2 | 2 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/3 | 3 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/4 | 4 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/5 | 5 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/6 | 6 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/7 | 7 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/8 | 8 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/9 | 9 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/10 | 10 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/11 | 11 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/12 | 12 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/13 | 13 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/14 | 14 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/15 | 15 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/16 | 16 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/17 | 17 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/18 | 18 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/19 | 19 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/20 | 20 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/21 | 21 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/22 | 22 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/23 | 23 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/24 | 24 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/25 | 25 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/26 | 26 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/27 | 27 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/28 | 28 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/29 | 29 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/30 | 30 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/31 | 31 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/32 | 32 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |


## Edgecore EPS202

Profile Name (to use in switch object `.spec.profile`): **edgecore-eps202**

Other names: Edgecore AS4630-54PE

**Supported roles**: **spine**, **leaf (limited)**

Switch Silicon: **Broadcom TD3-X3**

Ports Summary: **48xRJ45-1G, 4xSFP28-25G, 2xQSFP28-100G**

Notes: Doesn't support StaticExternals and ExternalAttachments with VLANs due to the lack of subinterfaces support.

**Supported features:**

- Subinterfaces: false
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: false
- ESLAG: true
- ECMP RoCE QPN hashing: false

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/2 | 2 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/3 | 3 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/4 | 4 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/5 | 5 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/6 | 6 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/7 | 7 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/8 | 8 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/9 | 9 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/10 | 10 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/11 | 11 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/12 | 12 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/13 | 13 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/14 | 14 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/15 | 15 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/16 | 16 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/17 | 17 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/18 | 18 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/19 | 19 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/20 | 20 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/21 | 21 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/22 | 22 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/23 | 23 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/24 | 24 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/25 | 25 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/26 | 26 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/27 | 27 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/28 | 28 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/29 | 29 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/30 | 30 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/31 | 31 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/32 | 32 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/33 | 33 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/34 | 34 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/35 | 35 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/36 | 36 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/37 | 37 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/38 | 38 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/39 | 39 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/40 | 40 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/41 | 41 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/42 | 42 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/43 | 43 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/44 | 44 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/45 | 45 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/46 | 46 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/47 | 47 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/48 | 48 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/49 | 49 | Direct |  | 25G | 1G, 10G, 25G |
| E1/50 | 50 | Direct |  | 25G | 1G, 10G, 25G |
| E1/51 | 51 | Direct |  | 25G | 1G, 10G, 25G |
| E1/52 | 52 | Direct |  | 25G | 1G, 10G, 25G |
| E1/53 | 53 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/54 | 54 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |


## Edgecore EPS203

Profile Name (to use in switch object `.spec.profile`): **edgecore-eps203**

Other names: Edgecore AS4630-54NPE

**Supported roles**: **leaf (limited)**

Switch Silicon: **Broadcom TD3-X3**

Ports Summary: **36xRJ45-2.5G, 12xRJ45-10G, 4xSFP28-25G, 2xQSFP28-100G**

Notes: Doesn't support StaticExternals and ExternalAttachments with VLANs due to the lack of subinterfaces support.

**Supported features:**

- Subinterfaces: false
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: false
- ESLAG: true
- ECMP RoCE QPN hashing: false

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/2 | 2 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/3 | 3 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/4 | 4 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/5 | 5 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/6 | 6 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/7 | 7 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/8 | 8 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/9 | 9 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/10 | 10 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/11 | 11 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/12 | 12 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/13 | 13 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/14 | 14 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/15 | 15 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/16 | 16 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/17 | 17 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/18 | 18 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/19 | 19 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/20 | 20 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/21 | 21 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/22 | 22 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/23 | 23 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/24 | 24 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/25 | 25 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/26 | 26 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/27 | 27 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/28 | 28 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/29 | 29 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/30 | 30 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/31 | 31 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/32 | 32 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/33 | 33 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/34 | 34 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/35 | 35 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/36 | 36 | Direct |  | 2.5G | 1G, 2.5G, AutoNeg supported (default: true) |
| E1/37 | 37 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/38 | 38 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/39 | 39 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/40 | 40 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/41 | 41 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/42 | 42 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/43 | 43 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/44 | 44 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/45 | 45 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/46 | 46 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/47 | 47 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/48 | 48 | Direct |  | 10G | 1G, 10G, AutoNeg supported (default: true) |
| E1/49 | 49 | Direct |  | 25G | 1G, 10G, 25G |
| E1/50 | 50 | Direct |  | 25G | 1G, 10G, 25G |
| E1/51 | 51 | Direct |  | 25G | 1G, 10G, 25G |
| E1/52 | 52 | Direct |  | 25G | 1G, 10G, 25G |
| E1/53 | 53 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |
| E1/54 | 54 | Breakout |  | 1x100G | 1x100G, 1x40G, 4x10G, 4x25G |


## NVIDIA SN2201

Profile Name (to use in switch object `.spec.profile`): **nvidia-sn2201**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **NVIDIA Spectrum**

Ports Summary: **48xRJ45-1G, 4xQSFP28-100G**

Notes: Ports 49 and 51 support up to 5W transceivers, ports 50 and 52 up to 3.5W.

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: false
- ECMP RoCE QPN hashing: N/A

**Hardware Resources:**

- Maximum ports supported: **64**

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/2 | 2 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/3 | 3 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/4 | 4 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/5 | 5 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/6 | 6 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/7 | 7 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/8 | 8 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/9 | 9 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/10 | 10 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/11 | 11 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/12 | 12 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/13 | 13 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/14 | 14 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/15 | 15 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/16 | 16 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/17 | 17 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/18 | 18 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/19 | 19 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/20 | 20 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/21 | 21 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/22 | 22 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/23 | 23 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/24 | 24 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/25 | 25 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/26 | 26 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/27 | 27 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/28 | 28 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/29 | 29 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/30 | 30 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/31 | 31 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/32 | 32 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/33 | 33 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/34 | 34 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/35 | 35 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/36 | 36 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/37 | 37 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/38 | 38 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/39 | 39 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/40 | 40 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/41 | 41 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/42 | 42 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/43 | 43 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/44 | 44 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/45 | 45 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/46 | 46 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/47 | 47 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/48 | 48 | Direct |  | 1G | 1G, AutoNeg supported (default: true) |
| E1/49 | 49 | Breakout |  | 1x100G | 1x100G, 1x25G, 1x40G, 1x50G, 2x25G, 2x40G, 2x50G, 4x10G |
| E1/50 | 50 | Breakout |  | 1x100G | 1x100G, 1x25G, 1x40G, 1x50G, 2x25G, 2x40G, 2x50G, 4x10G |
| E1/51 | 51 | Breakout |  | 1x100G | 1x100G, 1x25G, 1x40G, 1x50G, 2x25G, 2x40G, 2x50G, 4x10G |
| E1/52 | 52 | Breakout |  | 1x100G | 1x100G, 1x25G, 1x40G, 1x50G, 2x25G, 2x40G, 2x50G, 4x10G |


## NVIDIA SN2700

Profile Name (to use in switch object `.spec.profile`): **nvidia-sn2700**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **NVIDIA Spectrum**

Ports Summary: **32xQSFP28-100G**

Notes: Breaking out an odd port into 4 ports disables the even port next to it. Only ports 1, 2, 31 and 32 support 5W transceivers.

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: false
- ECMP RoCE QPN hashing: N/A

**Hardware Resources:**

- Maximum ports supported: **64**

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout (mode with \* disables E1/2) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/2 | 2 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/3 | 3 | Breakout (mode with \* disables E1/4) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/4 | 4 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/5 | 5 | Breakout (mode with \* disables E1/6) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/6 | 6 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/7 | 7 | Breakout (mode with \* disables E1/8) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/8 | 8 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/9 | 9 | Breakout (mode with \* disables E1/10) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/10 | 10 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/11 | 11 | Breakout (mode with \* disables E1/12) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/12 | 12 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/13 | 13 | Breakout (mode with \* disables E1/14) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/14 | 14 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/15 | 15 | Breakout (mode with \* disables E1/16) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/16 | 16 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/17 | 17 | Breakout (mode with \* disables E1/18) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/18 | 18 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/19 | 19 | Breakout (mode with \* disables E1/20) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/20 | 20 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/21 | 21 | Breakout (mode with \* disables E1/22) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/22 | 22 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/23 | 23 | Breakout (mode with \* disables E1/24) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/24 | 24 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/25 | 25 | Breakout (mode with \* disables E1/26) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/26 | 26 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/27 | 27 | Breakout (mode with \* disables E1/28) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/28 | 28 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/29 | 29 | Breakout (mode with \* disables E1/30) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/30 | 30 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |
| E1/31 | 31 | Breakout (mode with \* disables E1/32) |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G, 4x10G\*, 4x1G\*, 4x25G\* |
| E1/32 | 32 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x50G, 2x25G, 2x50G |


## NVIDIA SN3700C

Profile Name (to use in switch object `.spec.profile`): **nvidia-sn3700c**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **NVIDIA Spectrum-2**

Ports Summary: **32xQSFP28-100G**

Notes: Ports 1, 2, 31 and 32 support up to 5W transceivers, ports 3-30 up to 3.5W.

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: N/A

**Hardware Resources:**

- Maximum ports supported: **128**

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/2 | 2 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/3 | 3 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/4 | 4 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/5 | 5 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/6 | 6 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/7 | 7 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/8 | 8 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/9 | 9 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/10 | 10 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/11 | 11 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/12 | 12 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/13 | 13 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/14 | 14 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/15 | 15 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/16 | 16 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/17 | 17 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/18 | 18 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/19 | 19 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/20 | 20 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/21 | 21 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/22 | 22 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/23 | 23 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/24 | 24 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/25 | 25 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/26 | 26 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/27 | 27 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/28 | 28 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/29 | 29 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/30 | 30 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/31 | 31 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |
| E1/32 | 32 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x1G, 1x25G, 1x40G, 1x50G, 2x25G, 2x50G, 4x10G, 4x1G, 4x25G |


## NVIDIA SN4600

Profile Name (to use in switch object `.spec.profile`): **nvidia-sn4600**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **NVIDIA Spectrum-3**

Ports Summary: **64xQSFP56-200G**

Notes: Breaking out an odd port into 4 ports disables the even port next to it. All ports support up to 5W transceivers, ports 49-50, 53-54, 57-58 and 61-62 up to 6.5W.

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: N/A

**Hardware Resources:**

- Maximum ports supported: **128**

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout (mode with \* disables E1/2) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/2 | 2 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/3 | 3 | Breakout (mode with \* disables E1/4) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/4 | 4 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/5 | 5 | Breakout (mode with \* disables E1/6) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/6 | 6 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/7 | 7 | Breakout (mode with \* disables E1/8) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/8 | 8 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/9 | 9 | Breakout (mode with \* disables E1/10) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/10 | 10 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/11 | 11 | Breakout (mode with \* disables E1/12) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/12 | 12 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/13 | 13 | Breakout (mode with \* disables E1/14) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/14 | 14 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/15 | 15 | Breakout (mode with \* disables E1/16) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/16 | 16 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/17 | 17 | Breakout (mode with \* disables E1/18) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/18 | 18 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/19 | 19 | Breakout (mode with \* disables E1/20) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/20 | 20 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/21 | 21 | Breakout (mode with \* disables E1/22) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/22 | 22 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/23 | 23 | Breakout (mode with \* disables E1/24) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/24 | 24 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/25 | 25 | Breakout (mode with \* disables E1/26) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/26 | 26 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/27 | 27 | Breakout (mode with \* disables E1/28) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/28 | 28 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/29 | 29 | Breakout (mode with \* disables E1/30) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/30 | 30 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/31 | 31 | Breakout (mode with \* disables E1/32) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/32 | 32 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/33 | 33 | Breakout (mode with \* disables E1/34) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/34 | 34 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/35 | 35 | Breakout (mode with \* disables E1/36) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/36 | 36 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/37 | 37 | Breakout (mode with \* disables E1/38) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/38 | 38 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/39 | 39 | Breakout (mode with \* disables E1/40) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/40 | 40 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/41 | 41 | Breakout (mode with \* disables E1/42) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/42 | 42 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/43 | 43 | Breakout (mode with \* disables E1/44) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/44 | 44 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/45 | 45 | Breakout (mode with \* disables E1/46) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/46 | 46 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/47 | 47 | Breakout (mode with \* disables E1/48) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/48 | 48 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/49 | 49 | Breakout (mode with \* disables E1/50) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/50 | 50 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/51 | 51 | Breakout (mode with \* disables E1/52) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/52 | 52 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/53 | 53 | Breakout (mode with \* disables E1/54) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/54 | 54 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/55 | 55 | Breakout (mode with \* disables E1/56) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/56 | 56 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/57 | 57 | Breakout (mode with \* disables E1/58) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/58 | 58 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/59 | 59 | Breakout (mode with \* disables E1/60) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/60 | 60 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/61 | 61 | Breakout (mode with \* disables E1/62) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/62 | 62 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |
| E1/63 | 63 | Breakout (mode with \* disables E1/64) |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G, 4x10G\*, 4x25G\*, 4x50G\* |
| E1/64 | 64 | Breakout |  | 1x200G | 1x100G, 1x200G, 1x25G, 1x50G, 2x100G, 2x10G, 2x1G, 2x25G, 2x50G |


## NVIDIA SN4600C

Profile Name (to use in switch object `.spec.profile`): **nvidia-sn4600c**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **NVIDIA Spectrum-3**

Ports Summary: **64xQSFP28-100G**

Notes: Breaking out an odd port into 4 ports disables the even port next to it.

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: N/A

**Hardware Resources:**

- Maximum ports supported: **128**

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout (mode with \* disables E1/2) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/2 | 2 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/3 | 3 | Breakout (mode with \* disables E1/4) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/4 | 4 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/5 | 5 | Breakout (mode with \* disables E1/6) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/6 | 6 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/7 | 7 | Breakout (mode with \* disables E1/8) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/8 | 8 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/9 | 9 | Breakout (mode with \* disables E1/10) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/10 | 10 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/11 | 11 | Breakout (mode with \* disables E1/12) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/12 | 12 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/13 | 13 | Breakout (mode with \* disables E1/14) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/14 | 14 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/15 | 15 | Breakout (mode with \* disables E1/16) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/16 | 16 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/17 | 17 | Breakout (mode with \* disables E1/18) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/18 | 18 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/19 | 19 | Breakout (mode with \* disables E1/20) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/20 | 20 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/21 | 21 | Breakout (mode with \* disables E1/22) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/22 | 22 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/23 | 23 | Breakout (mode with \* disables E1/24) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/24 | 24 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/25 | 25 | Breakout (mode with \* disables E1/26) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/26 | 26 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/27 | 27 | Breakout (mode with \* disables E1/28) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/28 | 28 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/29 | 29 | Breakout (mode with \* disables E1/30) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/30 | 30 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/31 | 31 | Breakout (mode with \* disables E1/32) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/32 | 32 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/33 | 33 | Breakout (mode with \* disables E1/34) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/34 | 34 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/35 | 35 | Breakout (mode with \* disables E1/36) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/36 | 36 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/37 | 37 | Breakout (mode with \* disables E1/38) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/38 | 38 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/39 | 39 | Breakout (mode with \* disables E1/40) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/40 | 40 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/41 | 41 | Breakout (mode with \* disables E1/42) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/42 | 42 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/43 | 43 | Breakout (mode with \* disables E1/44) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/44 | 44 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/45 | 45 | Breakout (mode with \* disables E1/46) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/46 | 46 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/47 | 47 | Breakout (mode with \* disables E1/48) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/48 | 48 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/49 | 49 | Breakout (mode with \* disables E1/50) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/50 | 50 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/51 | 51 | Breakout (mode with \* disables E1/52) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/52 | 52 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/53 | 53 | Breakout (mode with \* disables E1/54) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/54 | 54 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/55 | 55 | Breakout (mode with \* disables E1/56) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/56 | 56 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/57 | 57 | Breakout (mode with \* disables E1/58) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/58 | 58 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/59 | 59 | Breakout (mode with \* disables E1/60) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/60 | 60 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/61 | 61 | Breakout (mode with \* disables E1/62) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/62 | 62 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |
| E1/63 | 63 | Breakout (mode with \* disables E1/64) |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G, 4x10G\*, 4x25G\* |
| E1/64 | 64 | Breakout |  | 1x100G | 1x100G, 1x10G, 1x25G, 1x40G, 1x50G, 2x10G, 2x25G, 2x50G |


## NVIDIA SN4700

Profile Name (to use in switch object `.spec.profile`): **nvidia-sn4700**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **NVIDIA Spectrum-3**

Ports Summary: **32xQSFPDD-400G**

Notes: Breaking out an odd port into 8 ports disables the even port next to it. All ports support up to 12W transceivers.

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: N/A

**Hardware Resources:**

- Maximum ports supported: **128**

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout (mode with \* disables E1/2) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/2 | 2 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/3 | 3 | Breakout (mode with \* disables E1/4) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/4 | 4 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/5 | 5 | Breakout (mode with \* disables E1/6) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/6 | 6 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/7 | 7 | Breakout (mode with \* disables E1/8) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/8 | 8 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/9 | 9 | Breakout (mode with \* disables E1/10) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/10 | 10 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/11 | 11 | Breakout (mode with \* disables E1/12) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/12 | 12 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/13 | 13 | Breakout (mode with \* disables E1/14) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/14 | 14 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/15 | 15 | Breakout (mode with \* disables E1/16) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/16 | 16 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/17 | 17 | Breakout (mode with \* disables E1/18) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/18 | 18 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/19 | 19 | Breakout (mode with \* disables E1/20) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/20 | 20 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/21 | 21 | Breakout (mode with \* disables E1/22) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/22 | 22 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/23 | 23 | Breakout (mode with \* disables E1/24) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/24 | 24 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/25 | 25 | Breakout (mode with \* disables E1/26) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/26 | 26 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/27 | 27 | Breakout (mode with \* disables E1/28) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/28 | 28 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/29 | 29 | Breakout (mode with \* disables E1/30) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/30 | 30 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |
| E1/31 | 31 | Breakout (mode with \* disables E1/32) |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G, 8x50G\* |
| E1/32 | 32 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x1G, 1x200G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x25G, 2x50G, 4x100G, 4x10G, 4x1G, 4x25G, 4x50G |


## NVIDIA SN5600

Profile Name (to use in switch object `.spec.profile`): **nvidia-sn5600**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **NVIDIA Spectrum-4**

Ports Summary: **64xOSFP-800G, 1xSFP28-25G**

Notes: Experimental, not tested on actual hardware. Transceiver orientation of bottom two rows of cages is upside down. Breaking out an odd port into 8 ports disables the even port next to it. All OSFP ports support up to 18W transceivers.

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: N/A

**Hardware Resources:**

- Maximum ports supported: **256** (bonus ports aren't counted)

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout (mode with \* disables E1/2) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/2 | 2 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/3 | 3 | Breakout (mode with \* disables E1/4) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/4 | 4 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/5 | 5 | Breakout (mode with \* disables E1/6) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/6 | 6 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/7 | 7 | Breakout (mode with \* disables E1/8) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/8 | 8 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/9 | 9 | Breakout (mode with \* disables E1/10) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/10 | 10 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/11 | 11 | Breakout (mode with \* disables E1/12) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/12 | 12 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/13 | 13 | Breakout (mode with \* disables E1/14) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/14 | 14 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/15 | 15 | Breakout (mode with \* disables E1/16) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/16 | 16 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/17 | 17 | Breakout (mode with \* disables E1/18) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/18 | 18 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/19 | 19 | Breakout (mode with \* disables E1/20) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/20 | 20 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/21 | 21 | Breakout (mode with \* disables E1/22) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/22 | 22 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/23 | 23 | Breakout (mode with \* disables E1/24) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/24 | 24 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/25 | 25 | Breakout (mode with \* disables E1/26) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/26 | 26 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/27 | 27 | Breakout (mode with \* disables E1/28) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/28 | 28 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/29 | 29 | Breakout (mode with \* disables E1/30) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/30 | 30 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/31 | 31 | Breakout (mode with \* disables E1/32) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/32 | 32 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/33 | 33 | Breakout (mode with \* disables E1/34) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/34 | 34 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/35 | 35 | Breakout (mode with \* disables E1/36) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/36 | 36 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/37 | 37 | Breakout (mode with \* disables E1/38) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/38 | 38 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/39 | 39 | Breakout (mode with \* disables E1/40) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/40 | 40 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/41 | 41 | Breakout (mode with \* disables E1/42) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/42 | 42 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/43 | 43 | Breakout (mode with \* disables E1/44) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/44 | 44 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/45 | 45 | Breakout (mode with \* disables E1/46) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/46 | 46 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/47 | 47 | Breakout (mode with \* disables E1/48) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/48 | 48 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/49 | 49 | Breakout (mode with \* disables E1/50) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/50 | 50 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/51 | 51 | Breakout (mode with \* disables E1/52) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/52 | 52 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/53 | 53 | Breakout (mode with \* disables E1/54) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/54 | 54 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/55 | 55 | Breakout (mode with \* disables E1/56) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/56 | 56 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/57 | 57 | Breakout (mode with \* disables E1/58) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/58 | 58 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/59 | 59 | Breakout (mode with \* disables E1/60) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/60 | 60 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/61 | 61 | Breakout (mode with \* disables E1/62) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/62 | 62 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/63 | 63 | Breakout (mode with \* disables E1/64) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/64 | 64 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/65 | 65 | Direct (bonus) |  | 25G | 1G, 10G, 25G, AutoNeg supported (default: true) |


## NVIDIA SN5610

Profile Name (to use in switch object `.spec.profile`): **nvidia-sn5610**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **NVIDIA Spectrum-4**

Ports Summary: **64xOSFP-800G, 2xSFP28-25G**

Notes: Transceiver orientation of bottom two rows of cages is upside down. Breaking out an odd port into 8 ports disables the even port next to it. All OSFP ports support up to 18W transceivers.

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: N/A

**Hardware Resources:**

- Maximum ports supported: **256** (bonus ports aren't counted)

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout (mode with \* disables E1/2) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/2 | 2 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/3 | 3 | Breakout (mode with \* disables E1/4) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/4 | 4 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/5 | 5 | Breakout (mode with \* disables E1/6) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/6 | 6 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/7 | 7 | Breakout (mode with \* disables E1/8) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/8 | 8 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/9 | 9 | Breakout (mode with \* disables E1/10) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/10 | 10 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/11 | 11 | Breakout (mode with \* disables E1/12) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/12 | 12 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/13 | 13 | Breakout (mode with \* disables E1/14) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/14 | 14 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/15 | 15 | Breakout (mode with \* disables E1/16) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/16 | 16 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/17 | 17 | Breakout (mode with \* disables E1/18) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/18 | 18 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/19 | 19 | Breakout (mode with \* disables E1/20) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/20 | 20 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/21 | 21 | Breakout (mode with \* disables E1/22) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/22 | 22 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/23 | 23 | Breakout (mode with \* disables E1/24) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/24 | 24 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/25 | 25 | Breakout (mode with \* disables E1/26) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/26 | 26 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/27 | 27 | Breakout (mode with \* disables E1/28) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/28 | 28 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/29 | 29 | Breakout (mode with \* disables E1/30) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/30 | 30 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/31 | 31 | Breakout (mode with \* disables E1/32) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/32 | 32 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/33 | 33 | Breakout (mode with \* disables E1/34) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/34 | 34 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/35 | 35 | Breakout (mode with \* disables E1/36) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/36 | 36 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/37 | 37 | Breakout (mode with \* disables E1/38) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/38 | 38 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/39 | 39 | Breakout (mode with \* disables E1/40) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/40 | 40 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/41 | 41 | Breakout (mode with \* disables E1/42) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/42 | 42 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/43 | 43 | Breakout (mode with \* disables E1/44) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/44 | 44 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/45 | 45 | Breakout (mode with \* disables E1/46) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/46 | 46 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/47 | 47 | Breakout (mode with \* disables E1/48) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/48 | 48 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/49 | 49 | Breakout (mode with \* disables E1/50) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/50 | 50 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/51 | 51 | Breakout (mode with \* disables E1/52) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/52 | 52 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/53 | 53 | Breakout (mode with \* disables E1/54) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/54 | 54 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/55 | 55 | Breakout (mode with \* disables E1/56) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/56 | 56 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/57 | 57 | Breakout (mode with \* disables E1/58) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/58 | 58 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/59 | 59 | Breakout (mode with \* disables E1/60) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/60 | 60 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/61 | 61 | Breakout (mode with \* disables E1/62) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/62 | 62 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/63 | 63 | Breakout (mode with \* disables E1/64) |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G, 8x100G\*, 8x10G\*, 8x25G\*, 8x50G\* |
| E1/64 | 64 | Breakout |  | 1x800G | 1x100G, 1x10G, 1x200G, 1x25G, 1x400G, 1x50G, 1x800G, 2x100G, 2x200G, 2x25G, 2x400G, 2x50G, 4x100G, 4x10G, 4x200G, 4x25G, 4x50G |
| E1/65 | 65 | Direct (bonus) |  | 25G | 1G, 10G, 25G, AutoNeg supported (default: true) |
| E1/66 | 66 | Direct (bonus) |  | 25G | 1G, 10G, 25G, AutoNeg supported (default: true) |


## Supermicro SSE-C4632SB

Profile Name (to use in switch object `.spec.profile`): **supermicro-sse-c4632sb**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **Broadcom TD3-X7 3.2T**

Ports Summary: **32xQSFP28-100G, 1xSFP28-10G**

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: false

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/2 | 2 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/3 | 3 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/4 | 4 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/5 | 5 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/6 | 6 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/7 | 7 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/8 | 8 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/9 | 9 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/10 | 10 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/11 | 11 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/12 | 12 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/13 | 13 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/14 | 14 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/15 | 15 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/16 | 16 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/17 | 17 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/18 | 18 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/19 | 19 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/20 | 20 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/21 | 21 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/22 | 22 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/23 | 23 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/24 | 24 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/25 | 25 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/26 | 26 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/27 | 27 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/28 | 28 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/29 | 29 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/30 | 30 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/31 | 31 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/32 | 32 | Breakout |  | 1x100G | 1x100G, 1x40G, 1x50G, 2x50G, 4x10G, 4x25G |
| E1/33 | 33 | Direct |  | 10G | 1G, 10G |


## UfiSpace S9300

Profile Name (to use in switch object `.spec.profile`): **ufispace-s9300**

**Supported roles**: **spine**, **leaf**

Switch Silicon: **Broadcom TD4-X11**

Ports Summary: **32xQSFP56DD-400G, 2xSFP28-10G**

Notes: To prevent overheating only 8 ZR transceivers in ports 0,4,8,12,16,20,24,28 and/or only 6 OpenZr+ transceivers in ports 8,12,16,20,24,28. SFP ports are left-most ports, left of ports labeled MGMT.

**Supported features:**

- Subinterfaces: true
- ACLs: true
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: true

**Hardware Resources:**

- Number of pipelines: **8**

**Pipelines:**

| Pipeline | Max Ports | Front Panel Ports |
|----------|-----------|-------------------|
| 1 | 18 | 0, 1, 2, 3 |
| 2 | 18 | 4, 5, 6, 7 |
| 3 | 18 | 8, 9, 10, 11 |
| 4 | 18 | 12, 13, 14, 15 |
| 5 | 18 | 16, 17, 18, 19 |
| 6 | 18 | 20, 21, 22, 23 |
| 7 | 18 | 24, 25, 26, 27 |
| 8 | 18 | 28, 29, 30, 31 |

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 0 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/2 | 1 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/3 | 2 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/4 | 3 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/5 | 4 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/6 | 5 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/7 | 6 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/8 | 7 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/9 | 8 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/10 | 9 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/11 | 10 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/12 | 11 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/13 | 12 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/14 | 13 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/15 | 14 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/16 | 15 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/17 | 16 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/18 | 17 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/19 | 18 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/20 | 19 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/21 | 20 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/22 | 21 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/23 | 22 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/24 | 23 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/25 | 24 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/26 | 25 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/27 | 26 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/28 | 27 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/29 | 28 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/30 | 29 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/31 | 30 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/32 | 31 | Breakout |  | 1x400G | 1x100G, 1x10G, 1x25G, 1x400G, 1x40G, 1x50G, 2x100G, 2x200G, 2x40G, 2x50G, 4x100G, 4x10G, 8x10G, 8x25G, 8x50G |
| E1/33 | 32 | Direct |  | 10G | 1G, 10G |
| E1/34 | 33 | Direct |  | 10G | 1G, 10G |


## Virtual Switch

Profile Name (to use in switch object `.spec.profile`): **vs**

This is a virtual switch profile. It's for testing/demo purpose only with limited features and performance.

**Supported roles**: **spine**, **leaf**

Switch Silicon: **vs**

Ports Summary: **48xSFP28-25G**

**Supported features:**

- Subinterfaces: true
- ACLs: false
- L2VNI: true
- L3VNI: true
- RoCE: true
- ESLAG: true
- ECMP RoCE QPN hashing: false

**Available Ports:**

Label column is a port label on a physical switch.

| Port | Label | Type | Group | Default | Supported |
|------|-------|------|-------|---------|-----------|
| M1 |  | Management |  |  |  |
| E1/1 | 1 | Port Group | 1 | 25G | 10G, 25G |
| E1/2 | 2 | Port Group | 1 | 25G | 10G, 25G |
| E1/3 | 3 | Port Group | 1 | 25G | 10G, 25G |
| E1/4 | 4 | Port Group | 1 | 25G | 10G, 25G |
| E1/5 | 5 | Port Group | 2 | 25G | 10G, 25G |
| E1/6 | 6 | Port Group | 2 | 25G | 10G, 25G |
| E1/7 | 7 | Port Group | 2 | 25G | 10G, 25G |
| E1/8 | 8 | Port Group | 2 | 25G | 10G, 25G |
| E1/9 | 9 | Port Group | 3 | 25G | 10G, 25G |
| E1/10 | 10 | Port Group | 3 | 25G | 10G, 25G |
| E1/11 | 11 | Port Group | 3 | 25G | 10G, 25G |
| E1/12 | 12 | Port Group | 3 | 25G | 10G, 25G |
| E1/13 | 13 | Port Group | 4 | 25G | 10G, 25G |
| E1/14 | 14 | Port Group | 4 | 25G | 10G, 25G |
| E1/15 | 15 | Port Group | 4 | 25G | 10G, 25G |
| E1/16 | 16 | Port Group | 4 | 25G | 10G, 25G |
| E1/17 | 17 | Port Group | 5 | 25G | 10G, 25G |
| E1/18 | 18 | Port Group | 5 | 25G | 10G, 25G |
| E1/19 | 19 | Port Group | 5 | 25G | 10G, 25G |
| E1/20 | 20 | Port Group | 5 | 25G | 10G, 25G |
| E1/21 | 21 | Port Group | 6 | 25G | 10G, 25G |
| E1/22 | 22 | Port Group | 6 | 25G | 10G, 25G |
| E1/23 | 23 | Port Group | 6 | 25G | 10G, 25G |
| E1/24 | 24 | Port Group | 6 | 25G | 10G, 25G |
| E1/25 | 25 | Port Group | 7 | 25G | 10G, 25G |
| E1/26 | 26 | Port Group | 7 | 25G | 10G, 25G |
| E1/27 | 27 | Port Group | 7 | 25G | 10G, 25G |
| E1/28 | 28 | Port Group | 7 | 25G | 10G, 25G |
| E1/29 | 29 | Port Group | 8 | 25G | 10G, 25G |
| E1/30 | 30 | Port Group | 8 | 25G | 10G, 25G |
| E1/31 | 31 | Port Group | 8 | 25G | 10G, 25G |
| E1/32 | 32 | Port Group | 8 | 25G | 10G, 25G |
| E1/33 | 33 | Port Group | 9 | 25G | 10G, 25G |
| E1/34 | 34 | Port Group | 9 | 25G | 10G, 25G |
| E1/35 | 35 | Port Group | 9 | 25G | 10G, 25G |
| E1/36 | 36 | Port Group | 9 | 25G | 10G, 25G |
| E1/37 | 37 | Port Group | 10 | 25G | 10G, 25G |
| E1/38 | 38 | Port Group | 10 | 25G | 10G, 25G |
| E1/39 | 39 | Port Group | 10 | 25G | 10G, 25G |
| E1/40 | 40 | Port Group | 10 | 25G | 10G, 25G |
| E1/41 | 41 | Port Group | 11 | 25G | 10G, 25G |
| E1/42 | 42 | Port Group | 11 | 25G | 10G, 25G |
| E1/43 | 43 | Port Group | 11 | 25G | 10G, 25G |
| E1/44 | 44 | Port Group | 11 | 25G | 10G, 25G |
| E1/45 | 45 | Port Group | 12 | 25G | 10G, 25G |
| E1/46 | 46 | Port Group | 12 | 25G | 10G, 25G |
| E1/47 | 47 | Port Group | 12 | 25G | 10G, 25G |
| E1/48 | 48 | Port Group | 12 | 25G | 10G, 25G |


