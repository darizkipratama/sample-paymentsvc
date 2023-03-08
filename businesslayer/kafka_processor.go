package businesslayer

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/gommon/log"
	"github.com/lovoo/goka"
	"github.com/lovoo/goka/codec"

	"ahsan_payverificator/config"
	"ahsan_payverificator/transaction_pools/delivery/kafka"
)

// var tmc *goka.TopicManagerConfig

func RunProcessor(group goka.Group, init chan struct{}, tmc *goka.TopicManagerConfig) {
	// cb := func(ctx goka.Context, msg interface{}) {
	// 	// var message string
	// 	if val := ctx.Value(); val != nil {
	// 		log.Debug("Received: %s", msg.(string))
	// 	}
	// 	fmt.Println("Received: %s", msg.(string))
	// 	// processNewPaymentRequest(msg.(string))
	// 	// log.Info("Processed New Message Request: %s", message)
	// }
	var requestInbox goka.Stream
	var topupInbox goka.Stream
	var transactionInbox goka.Stream

	requestInbox = "request-payment-in"
	topupInbox = "request-topup-out"
	transactionInbox = "request-transaction-out"

	config := config.KafkaNew().(*config.KafkaConfig)

	log.Debug("Define Group")

	g := goka.DefineGroup(group,
		goka.Input(requestInbox, new(codec.String), kafka.ProcessPendingTransactionPools),
		goka.Input(topupInbox, new(codec.String), kafka.ProcessTopupIntoTransactionPools),
		goka.Input(transactionInbox, new(codec.String), kafka.ProcessTransactionIntoTransactionPools),
		goka.Persist(new(codec.String)),
	)

	log.Debug("Fork Process")

	p, err := goka.NewProcessor(config.KafkaBrokers,
		g,
		goka.WithTopicManagerBuilder(goka.TopicManagerBuilderWithTopicManagerConfig(tmc)),
		goka.WithConsumerGroupBuilder(goka.DefaultConsumerGroupBuilder),
	)
	if err != nil {
		log.Fatalf("error creating processor: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan bool)

	go func() {
		defer close(done)
		if err = p.Run(ctx); err != nil {
			log.Fatalf("error running processor: %v", err)
		} else {
			log.Printf("Processor shutdown cleanly")
		}
	}()

	wait := make(chan os.Signal, 1)
	signal.Notify(wait, syscall.SIGINT, syscall.SIGTERM)
	<-wait   // wait for SIGINT/SIGTERM
	cancel() // gracefully stop processor
	<-done
}
