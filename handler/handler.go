package handler

import (
	"context"
	"fmt"
	"log"
	"math"

	clients "github.com/Aleksandr-gif1/feedback-bot/clients/openweather"
	"github.com/Aleksandr-gif1/feedback-bot/modles"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type userRepository interface {
	GetUserCity(ctx context.Context, UserID int64) (string, error)
	CreatUser(ctx context.Context, UserID int64) error
	UpdateCity(ctx context.Context, UserID int64, city string) error
	GetUser(ctx context.Context, userID int64) (*modles.User, error)
}

type Handler struct {
	bot      *tgbotapi.BotAPI
	owClient *clients.OpenWeatherClient
	userRepo userRepository
}

func New(bot *tgbotapi.BotAPI, owClient *clients.OpenWeatherClient, userRepo userRepository) *Handler {
	return &Handler{
		bot:      bot,
		owClient: owClient,
		userRepo: userRepo,
	}
}

func (h *Handler) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := h.bot.GetUpdatesChan(u)

	for update := range updates {
		h.handleUpdate(update)
	}
}

// обработчик запросов
func (h *Handler) handleUpdate(update tgbotapi.Update) {
	if update.Message == nil {
		return
	}
	ctx := context.Background()

	if update.Message.IsCommand() {
		err := h.enshureUser(ctx, update)
		if err != nil {
			log.Println("Error enshureUser: %w", err)
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Произошла ошибка")
			msg.ReplyToMessageID = update.Message.MessageID
			return
		}

		switch update.Message.Command() {
		// case "start"
		case "city":
			h.handleSetSetCity(ctx, update)
			return
		case "weather":
			h.handleSendWether(ctx, update)
			return
		default:
			h.handleUnknownCommand(ctx, update)
			return

		}
	}

}

func (h *Handler) handleSetSetCity(ctx context.Context, update tgbotapi.Update) {
	city := update.Message.CommandArguments()
	err := h.userRepo.UpdateCity(ctx, update.Message.From.ID, city)
	if err != nil {
		log.Println("Error userRepo.UpdateCity: ", err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Произошла ошибка")
		msg.ReplyToMessageID = update.Message.MessageID
		return
	}
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Город усстановлен: %s", city))
	msg.ReplyToMessageID = update.Message.MessageID
	h.bot.Send(msg)
}

func (h *Handler) handleSendWether(ctx context.Context, update tgbotapi.Update) {
	city, err := h.userRepo.GetUserCity(ctx, update.Message.From.ID)
	if err != nil {
		log.Println("Error userRepo.GetUserCity: ", err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Город усстановлен %s", city))
		msg.ReplyToMessageID = update.Message.MessageID
		return
	}

	if city == "" {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Сначала установите город с помощью команды /city\n Пример: /city Москва")
		msg.ReplyToMessageID = update.Message.MessageID
		h.bot.Send(msg)
		return
	}

	coordinates, err := h.owClient.Coordinates(city)
	if err != nil {
		log.Printf("Error with coordinates: %w", err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Не смогл получить координаты")
		msg.ReplyToMessageID = update.Message.MessageID
		return
	}

	weather, err := h.owClient.City(coordinates.Lat, coordinates.Lon)
	if err != nil {
		log.Printf("errror owCleintWeather: %w", err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Не смогли получить город")
		msg.ReplyToMessageID = update.Message.MessageID
		return
	}
	msg := tgbotapi.NewMessage(
		update.Message.Chat.ID, fmt.Sprintf("Погода в %s: %d°C \n Облачность: %d", city, int(math.Round(weather.Temp)), weather.Clouds),
	)

	msg.ReplyToMessageID = update.Message.MessageID

	h.bot.Send(msg)
	return
}

func (h *Handler) handleUnknownCommand(ctx context.Context, update tgbotapi.Update) {
	log.Printf("Unknown comand [%s] %s", update.Message.From.UserName, update.Message.Text)
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "такая команда не доступна")
	msg.ReplyToMessageID = update.Message.MessageID
	h.bot.Send(msg)
}

func (h *Handler) enshureUser(ctx context.Context, update tgbotapi.Update) error {
	user, err := h.userRepo.GetUser(ctx, update.Message.From.ID)
	if err != nil {

		return fmt.Errorf("Error userRepo.Getuser:%w", err)
	}

	if user == nil {
		err := h.userRepo.CreatUser(ctx, update.Message.From.ID)
		if err != nil {
			return fmt.Errorf("Error userRepo.Createuser:%w", err)
		}
	}
	return nil
}
