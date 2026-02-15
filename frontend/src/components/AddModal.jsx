import React, { useState } from 'react';
import DatePicker from 'react-datepicker';
import 'react-datepicker/dist/react-datepicker.css';

const AddModal = ({ onAdd, onClose }) => {
  const [tableNumber, setTableNumber] = useState('');
  const [name, setName] = useState('');
  const [selectedDate, setSelectedDate] = useState(null);
  const [selectedTime, setSelectedTime] = useState('');
  const [phone, setPhone] = useState('');

  const handleSubmit = (e) => {
    e.preventDefault();

    if (!tableNumber || !name || !selectedDate || !selectedTime || !phone) {
      alert('Заполните все поля!');
      return;
    }

    const today = new Date();
    today.setHours(0, 0, 0, 0);

    if (selectedDate < today) {
      alert('Нельзя бронировать на прошедшие даты!');
      return;
    }

    const formattedDate = selectedDate.toLocaleDateString('ru-RU', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
    }).replace(/\//g, '.');

    onAdd({
      table_number: tableNumber,
      name,
      date: formattedDate,
      time: selectedTime,        
      phone,
    });
  };

  return (
    <div className="modal">
      <form onSubmit={handleSubmit}>
        <label>+ Стол</label>
        <input
          placeholder="Номер стола"
          value={tableNumber}
          onChange={(e) => setTableNumber(e.target.value)}
          required
        />

        <label>Имя</label>
        <input
          placeholder="Имя"
          value={name}
          onChange={(e) => setName(e.target.value)}
          required
        />

        <label>Дата</label>
        <DatePicker
          selected={selectedDate}
          onChange={(date) => setSelectedDate(date)}
          dateFormat="dd.MM.yyyy"
          placeholderText="Выберите дату"
          minDate={new Date()}
          className="date-input"
          calendarClassName="custom-calendar"
          showPopperArrow={false}
          popperPlacement="top-start"
          required
        />

        <label>Время</label>
        <input
          type="time"                
          value={selectedTime}
          onChange={(e) => setSelectedTime(e.target.value)}
          required
        />

        <label>Номер</label>
        <input
          placeholder="Номер"
          value={phone}
          onChange={(e) => setPhone(e.target.value)}
          required
        />

        <div className="modal-buttons">
          <button type="submit">Подтвердить</button>
          <button type="button" onClick={onClose}>Закрыть</button>
        </div>
      </form>
    </div>
  );
};

export default AddModal;