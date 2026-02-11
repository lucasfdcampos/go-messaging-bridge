package publisher

import "context"

// Publisher define a interface para publicação de mensagens
type Publisher interface {
	// Publish publica uma mensagem em um tópico/fila
	Publish(ctx context.Context, topic string, data interface{}) error

	// Close fecha as conexões e libera recursos
	Close() error
}
