package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	result, err := s.db.Exec("INSERT INTO parcels (client, status, address, created_at) VALUES :client, :status, :address, :created_at",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt),
	)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	// верните идентификатор последней добавленной записи
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	row := s.db.QueryRow("SELECT number, client, status, address, created_at FROM parcels WHERE number = :number",
		sql.Named("number", number))

	// заполните объект Parcel данными из таблицы
	p := Parcel{}
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		fmt.Println("ошибка в Get")
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	rows, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcels WHERE client = :client",
		sql.Named("client", client))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []Parcel
	for rows.Next() {
		var p Parcel
		err = rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			fmt.Println("ошибка в GetByClient")
		}
		res = append(res, p)
	}
	// заполните срез Parcel данными из таблицы

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("UPDATE parcels SET status = :status WHERE number = :number",
		sql.Named("number", number),
		sql.Named("status", status),
	)
	return err
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	var currentStatus string
	err := s.db.QueryRow("SELECT status FROM parcels WHERE number = :number",
		sql.Named("number", number),
	).Scan(&currentStatus)
	if err != nil {
		return err
	}
	if currentStatus != ParcelStatusRegistered {
		fmt.Println("статус не REGISTRED")
	}
	_, err = s.db.Exec("UPDATE parcels SET address = :address WHERE number = :number",
		sql.Named("number", number),
		sql.Named("address", address),
	)

	return err
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	var currentStatus string
	err := s.db.QueryRow("SELECT status FROM parcels WHERE number = :number",
		sql.Named("number", number)).
		Scan(&currentStatus)
	if err != nil {
		return err
	}
	if currentStatus != ParcelStatusRegistered {
		fmt.Println("статус не REGISTRED")
	}
	_, err = s.db.Exec("DELETE FROM parcels WHERE number = :number",
		sql.Named("number", number))
	return err
}
