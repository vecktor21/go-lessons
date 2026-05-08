package interfaces

type ICommandProcessor interface {
	Process(ch chan struct{})
	CliDescription() string
	CliCommand() string
	ShouldProcess(command string) bool
}
