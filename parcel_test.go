package main

import (
	"database/sql"
	"log"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatal(err)
		return
	}
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	add, err := store.Add(parcel)
	if err != nil {
		t.Fatal(err)
		return
	}
	require.NotEmpty(t, add)
	parcel.Number = add
	// get
	get, err := store.Get(add)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, parcel, get, "Ожидалось %+v, а получили %+v", parcel, get)
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel

	// delete
	err = store.Delete(add)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Get(add)
	assert.ErrorIs(t, err, sql.ErrNoRows)
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		t.Fatal(err)
		return
	}
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	add, err := store.Add(parcel)
	if err != nil {
		t.Fatal(err)
		return
	}
	defer store.Delete(add)
	require.NotEmpty(t, add)
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора

	// set address

	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	err = store.SetAddress(add, newAddress)
	if err != nil {
		t.Fatal(err)
	}
	// check

	get, err := store.Get(add)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Delete(add)
	require.NotEmpty(t, add)
	assert.Equal(t, newAddress, get.Address, "Ожидалось %+v, а получили %+v", newAddress, get.Address)
	// получите добавленную посылку и убедитесь, что адрес обновился
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		log.Println(err)
		return
	}
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel() // настройте подключение к БД

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	add, err := store.Add(parcel)
	if err != nil {
		t.Fatal(err)
		return
	}
	defer store.Delete(add)
	require.NotEmpty(t, add)

	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	oldStatus := parcel.Status
	newStatus := ParcelStatusDelivered
	err = store.SetStatus(add, newStatus)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, parcel.Status, oldStatus, "Ожидалось %+v, а получили %+v", parcel.Status, oldStatus)

	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	get, err := store.Get(add)
	if err != nil {
		t.Fatal(err)
	}
	require.NotEmpty(t, get)
	assert.Equal(t, "delivered", get.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		log.Println(err)
		return
	}
	defer db.Close()
	// настройте подключение к БД
	store := NewParcelStore(db)
	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		if err != nil {
			t.Fatal(err)
		}
		require.NotEmpty(t, id)
		defer store.Delete(id)
		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id
		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	if err != nil {
		t.Fatal(err)
	} // получите список посылок по идентификатору клиента, сохранённого в переменной client
	require.Equal(t, len(parcelMap), len(storedParcels)) // убедитесь в отсутствии ошибки
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных

	// check
	for _, parcel := range storedParcels {
		want, ok := parcelMap[parcel.Number]
		assert.True(t, ok, "посылка %d из БД отсутствует в parcelMap", parcel.Number)
		assert.Equal(t, want, parcel,
			"посылка %d не совпадает: ожидалось %+v, получили %+v", parcel.Number, want, parcel)
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		// убедитесь, что значения полей полученных посылок заполнены верно
	}
}
