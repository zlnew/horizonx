---
phase: 1
---
# Nova trial requirements

Requirements Nova reads for its trial in this repository. They describe behaviour the code already
has or gains through the trial tasks, and carry no other meaning.

### HXT-1 Agent version comparison · server
- HXT-1.1 The server SHALL treat an agent version that differs from its own only by a leading "v" or by surrounding spaces as the same version. Verify: auto

### HXT-2 Agent message counting · agent
- HXT-2.1 The agent connection SHALL count the messages it drops. Verify: auto

### HXT-3 Agent command order · agent
- HXT-3.1 The agent SHALL run the commands it receives in the order they arrived. Verify: auto

### HXT-4 Build description · build
- HXT-4.1 The build description SHALL never be empty. Verify: auto
