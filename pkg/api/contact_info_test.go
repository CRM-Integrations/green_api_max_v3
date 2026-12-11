package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestGetContactInfoWithEmptyAvatar проверяет, что пустой avatar не ломает разбор ответа:
// MAX отдаёт пустую строку у контакта без фотографии
func TestGetContactInfoWithEmptyAvatar(t *testing.T) {
	const responseBody = `{"avatar":"","name":"Иван","contactName":"Иван","chatId":"123456","lastSeen":0,"phoneNumber":79990000000}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(responseBody)); err != nil {
			t.Errorf("запись ответа: %v", err)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, WithClient(server.Client()))
	if err != nil {
		t.Fatalf("создание клиента: %v", err)
	}

	params := WaInstanceIdInstanceGetContactInfoApiTokenInstancePostParams{
		IdInstance:       "1101000001",
		ApiTokenInstance: "token",
	}
	request := NewOptWaInstanceIdInstanceGetContactInfoApiTokenInstancePostReq(
		WaInstanceIdInstanceGetContactInfoApiTokenInstancePostReq{
			ChatId: NewOptString("123456"),
		},
	)

	res, err := client.WaInstanceIdInstanceGetContactInfoApiTokenInstancePost(context.Background(), request, params)
	if err != nil {
		t.Fatalf("вызов GetContactInfo: %v", err)
	}

	ok, isExpectedType := res.(*WaInstanceIdInstanceGetContactInfoApiTokenInstancePostOKHeaders)
	if !isExpectedType {
		t.Fatalf("неожиданный тип ответа: %T", res)
	}

	phone, phoneSet := ok.Response.PhoneNumber.Get()
	if !phoneSet || phone != 79990000000 {
		t.Fatalf("телефон не разобран: значение %d, установлено %t", phone, phoneSet)
	}
	if !ok.Response.Avatar.IsSet() {
		t.Fatal("пустой avatar должен разбираться как значение поля, а не отбрасывать ответ")
	}
}
