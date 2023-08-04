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

func RunProcessor(group goka.Group, init chan struct{}, tmc *goka.TopicManagerConfig) {
	var requestInbox goka.Stream
	var cancelInbox goka.Stream
	var topupInbox goka.Stream
	var transactionInbox goka.Stream

	requestInbox = goka.Stream(os.Getenv("REQUESTINBOX"))
	cancelInbox = goka.Stream(os.Getenv("CANCELINBOX"))
	topupInbox = goka.Stream(os.Getenv("TOPUPINBOX"))
	transactionInbox = goka.Stream(os.Getenv("TRANSACTIONINBOX"))

	config := config.KafkaNew().(*config.KafkaConfig)

	log.Debug("Define Group")

	g := goka.DefineGroup(group,
		goka.Input(requestInbox, new(codec.String), kafka.ProcessPendingTransactionPools),
		goka.Input(topupInbox, new(codec.String), kafka.ProcessTopupIntoTransactionPools),
		goka.Input(transactionInbox, new(codec.String), kafka.ProcessTransactionIntoTransactionPools),
		goka.Input(cancelInbox, new(codec.String), kafka.ProcessCancelIntoTransactionPools),
		goka.Persist(new(codec.String)),
	)

	log.Debug("Fork Process")

	p, err := goka.NewProcessor(config.KafkaBrokers,
		g,
		goka.WithTopicManagerBuilder(goka.TopicManagerBuilderWithTopicManagerConfig(tmc)),
		goka.WithConsumerGroupBuilder(goka.DefaultConsumerGroupBuilder),
	)
	if err != nil {
		log.Printf("error creating processor: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan bool)

	go func() {
		defer close(done)
		if err = p.Run(ctx); err != nil {
			log.Printf("error running processor: %v", err)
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
