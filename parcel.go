package main

import (
	"database/sql"
	"fmt"
	"log"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	res, err := s.db.Exec("INSERT INTO parcel (client, status, address, created_at) VALUES (:client, :status, :address, :created_at)", // реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt),
	)

	if err != nil {
		log.Printf("Add: ошибка при вставке посылки: %v", err) // верните идентификатор последней добавленной записи
		return 0, err
	}

	id64, err := res.LastInsertId()
	if err != nil {
		log.Printf("Add: ошибка получения ID последней вставленной записи: %v", err)
		return 0, err
	}

	return int(id64), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	var num int
	var client int
	var status string
	var address string
	var createdAt string

	row := s.db.QueryRow("SELECT number, client, status, address, created_at FROM parcel WHERE number = :number", sql.Named("number", number)) // реализуйте чтение строки по заданному number

	err := row.Scan(&num, &client, &status, &address, &createdAt) // здесь из таблицы должна вернуться только одна строка
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("Get: посылка с номером %d не найдена", number)
			return Parcel{}, fmt.Errorf("посылка с номером %d не найдена", number)
		}
		log.Printf("Get: ошибка при чтении посылки: %v", err)
		return Parcel{}, err
	}
	// заполните объект Parcel данными из таблицы
	p := Parcel{
		Number:    num,
		Client:    client,
		Status:    status,
		Address:   address,
		CreatedAt: createdAt,
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	rows, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = :client", sql.Named("client", client)) // реализуйте чтение строк из таблицы parcel по заданному client
	if err != nil {
		log.Printf("GetByClient: ошибка при чтении посылок клиента %d: %v", client, err)
		return nil, err
	}
	defer rows.Close()

	var res []Parcel // заполните срез Parcel данными из таблицы

	for rows.Next() {
		var num int
		var cl int
		var status string
		var address string
		var createdAt string

		err := rows.Scan(&num, &cl, &status, &address, &createdAt) // здесь из таблицы может вернуться несколько строк

		if err != nil {
			log.Printf("GetByClient: ошибка при чтении посылок клиента %d: %v", client, err)
			return nil, err
		}

		p := Parcel{
			Number:    num,
			Client:    cl,
			Status:    status,
			Address:   address,
			CreatedAt: createdAt,
		}

		res = append(res, p)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if len(res) == 0 {
		return nil, fmt.Errorf("посылки для клиента %d не найдены", client)
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	_, err := s.db.Exec("UPDATE parcel SET status = :status WHERE number = :number", // реализуйте обновление статуса в таблице parcel
		sql.Named("status", status),
		sql.Named("number", number))
	if err != nil {
		log.Printf("SetStatus: ошибка обновления статуса для посылки %d: %v", number, err)
		return err
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	res, err := s.db.Exec("UPDATE parcel SET address = :address WHERE number = :number AND status = :status", // реализуйте обновление адреса в таблице parcel
		sql.Named("address", address),
		sql.Named("number", number),
		sql.Named("status", ParcelStatusRegistered))
	if err != nil {
		log.Printf("SetAddress: ошибка обновления адреса для посылки %d: %v", number, err)
		return err
	} // менять адрес можно только если значение статуса registered

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("адрес можно изменять только для посылок со статусом %s", ParcelStatusRegistered)
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	res, err := s.db.Exec("DELETE FROM parcel WHERE status = :status AND number = :number", // реализуйте удаление строки из таблицы parcel
		sql.Named("number", number),
		sql.Named("status", ParcelStatusRegistered))
	if err != nil {
		log.Printf("Delete: ошибка удаления посылки %d: %v", number, err)
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("удалять можно только если значение статуса %s и номер существуют", ParcelStatusRegistered)
	}

	return nil
}
