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
	res, err := s.db.Exec("INSERT INTO parcel(client,status,address,created_at) values (?,?,?,?)", p.Client, p.Status, p.Address, p.CreatedAt)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}
func (s ParcelStore) Get(number int) (Parcel, error) {
	row := s.db.QueryRow(
		`SELECT number, client, status, address, created_at FROM parcel WHERE number = ?`, number)
	p := Parcel{}
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return Parcel{}, err
	}
	return p, nil
}
func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	var res []Parcel
	row, err := s.db.Query(`select number,client,status,address,created_at from parcel WHERE client =?`, client)
	if err != nil {
		return nil, err
	}
	defer row.Close()
	for row.Next() {
		var p Parcel
		err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	if err := row.Err(); err != nil {
		return nil, err
	}
	return res, nil
}
func (s ParcelStore) SetStatus(number int, status string) error {
	upd, err := s.db.Exec(`UPDATE parcel SET status =? WHERE number =? `, status, number)
	if err != nil {
		return err
	}
	n, err := upd.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("посылка %d не найдена", number)
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	changeAdress, err := s.db.Exec(`UPDATE parcel SET address=? where number=? and status=?`, address, number, ParcelStatusRegistered)
	if err != nil {
		return err
	}
	n, err := changeAdress.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("посылка %d не найдена или статус посылки не %q", number, ParcelStatusRegistered)
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	del, err := s.db.Exec("DELETE FROM parcel WHERE number =? and status =?", number, ParcelStatusRegistered)
	if err != nil {
		return err
	}
	_, err = del.RowsAffected()
	if err != nil {
		return err
	}
	return nil
}
