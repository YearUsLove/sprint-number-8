package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

const table = `
CREATE TABLE parcel (
number INTEGER PRIMARY KEY AUTOINCREMENT,
client INTEGER NOT NULL,
status TEXT NOT NULL,
address TEXT NOT NULL,
created_at TEXT NOT NULL
);
`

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
	db, err := sql.Open("sqlite", ":memory:") // настройте подключение к БД
	require.NoError(t, err)
	defer db.Close()

	_, err = db.Exec(table)
	require.NoError(t, err)

	store := NewParcelStore(db)
	parcel := getTestParcel()

	id, err := store.Add(parcel) // add
	require.NoError(t, err)
	require.NotZero(t, id) // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора

	gotParcel, err := store.Get(id)                   // get
	require.NoError(t, err)                           // получите только что добавленную посылку, убедитесь в отсутствии ошибки
	require.Equal(t, parcel.Client, gotParcel.Client) // проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	require.Equal(t, parcel.Status, gotParcel.Status)
	require.Equal(t, parcel.Address, gotParcel.Address)
	require.Equal(t, parcel.CreatedAt, gotParcel.CreatedAt)

	err = store.Delete(id)  // delete
	require.NoError(t, err) // удалите добавленную посылку, убедитесь в отсутствии ошибки

	gotParcelAfterDelete, err := store.Get(id) // проверьте, что посылку больше нельзя получить из БД
	require.Error(t, err)
	require.Empty(t, gotParcelAfterDelete)

}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", ":memory:") // настройте подключение к БД
	require.NoError(t, err)

	defer db.Close()

	_, err = db.Exec(table)
	require.NoError(t, err)

	store := NewParcelStore(db)

	p := getTestParcel()
	id, err := store.Add(p)
	require.NoError(t, err)

	newAddress := "новый тестовый адрес"   // set address
	err = store.SetAddress(id, newAddress) // обновите адрес, убедитесь в отсутствии ошибки
	require.NoError(t, err)

	gotParcel, err := store.Get(id) // check
	require.NoError(t, err)         // получите добавленную посылку и убедитесь, что адрес обновился
	require.Equal(t, newAddress, gotParcel.Address)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", ":memory:") // настройте подключение к БД
	require.NoError(t, err)

	defer db.Close()

	_, err = db.Exec(table)
	require.NoError(t, err)

	store := NewParcelStore(db)

	p := getTestParcel()    // add
	id, err := store.Add(p) // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	require.NoError(t, err) // set status

	newStatus := ParcelStatusSent

	err = store.SetStatus(id, newStatus)
	require.NoError(t, err) // обновите статус, убедитесь в отсутствии ошибки

	gotParcel, err := store.Get(id) // check
	require.NoError(t, err)         // получите добавленную посылку и убедитесь, что статус обновился
	require.Equal(t, newStatus, gotParcel.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", ":memory:") // настройте подключение к БД
	require.NoError(t, err)

	defer db.Close()

	_, err = db.Exec(table)
	require.NoError(t, err)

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
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i]) // добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id     // обновляем идентификатор добавленной у посылки
		parcelMap[id] = parcels[i] // сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
	}

	// get by client
	storedParcels, err := store.GetByClient(client) // получите список посылок по идентификатору клиента, сохранённого в переменной client
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels)) // убедитесь в отсутствии ошибки

	// check
	for _, parcel := range storedParcels {
		expectedParcel, ok := parcelMap[parcel.Number] // в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		require.True(t, ok)

		// убедитесь, что все посылки из storedParcels есть в parcelMap
		require.Equal(t, expectedParcel.Client, parcel.Client)
		require.Equal(t, expectedParcel.Status, parcel.Status)
		require.Equal(t, expectedParcel.Address, parcel.Address)
		require.Equal(t, expectedParcel.CreatedAt, parcel.CreatedAt)
	}
}
