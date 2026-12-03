package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func TestAddGetDelete(t *testing.T) {

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err, "не удалось открыть БД")
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()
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
	err = store.Delete(add)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Get(add)
	assert.ErrorIs(t, err, sql.ErrNoRows)
}
func TestSetAddress(t *testing.T) {
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err, "не удалось открыть БД")
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()
	add, err := store.Add(parcel)
	if err != nil {
		t.Fatal(err)
		return
	}
	defer store.Delete(add)
	require.NotEmpty(t, add)
	newAddress := "new test address"
	err = store.SetAddress(add, newAddress)
	if err != nil {
		t.Fatal(err)
	}
	get, err := store.Get(add)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Delete(add)
	require.NotEmpty(t, add)
	assert.Equal(t, newAddress, get.Address, "Ожидалось %+v, а получили %+v", newAddress, get.Address)
}

func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err, "не удалось открыть БД")
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()
	add, err := store.Add(parcel)
	if err != nil {
		t.Fatal(err)
		return
	}
	defer store.Delete(add)
	require.NotEmpty(t, add)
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
	require.NoError(t, err, "не удалось открыть БД")
	defer db.Close()
	// настройте подключение к БД
	store := NewParcelStore(db)
	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		if err != nil {
			t.Fatal(err)
		}
		require.NotEmpty(t, id)
		defer store.Delete(id)
		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}
	storedParcels, err := store.GetByClient(client)
	if err != nil {
		t.Fatal(err)
	}
	require.Len(t, storedParcels, len(parcelMap))
	for _, parcel := range storedParcels {
		want, ok := parcelMap[parcel.Number]
		assert.True(t, ok, "посылка %d из БД отсутствует в parcelMap", parcel.Number)
		assert.Equal(t, want, parcel,
			"посылка %d не совпадает: ожидалось %+v, получили %+v", parcel.Number, want, parcel)
	}
}
