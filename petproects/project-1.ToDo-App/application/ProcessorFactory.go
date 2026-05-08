package application

import interfaces "todo-app/domain/interfaces"

type ProcessorFactory func() interfaces.ICommandProcessor
