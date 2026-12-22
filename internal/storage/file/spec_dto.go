package file_storage

type specDTO struct {
	RootFS     string        `json:"rootfs"`
	Command    []string      `json:"command"`
	Hostname   string        `json:"hostname"`
	WorkingDir string        `json:"working_dir"`
	Env        []envVarDTO   `json:"env"`
	Resources  resourcesDTO  `json:"resources"`
	Namespaces namespacesDTO `json:"namespaces"`
	IO         ioDTO         `json:"io"`
}

type envVarDTO struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type resourcesDTO struct {
	MemoryBytes *uint64      `json:"memory_bytes"`
	CPUQuota    *cpuQuotaDTO `json:"cpu_quota"`
	PidsLimit   *uint64      `json:"pids_limit"`
}

type cpuQuotaDTO struct {
	Quota  uint64 `json:"quota"`
	Period uint64 `json:"period"`
}

type namespacesDTO struct {
	PID     bool `json:"pid"`
	Mount   bool `json:"mount"`
	UTS     bool `json:"uts"`
	IPC     bool `json:"ipc"`
	Network bool `json:"network"`
	User    bool `json:"user"`
}

type ioDTO struct {
	AttachStdin  bool `json:"attach_stdin"`
	AttachStdout bool `json:"attach_stdout"`
	AttachStderr bool `json:"attach_stderr"`
}
