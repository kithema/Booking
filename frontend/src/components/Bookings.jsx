import React, { useEffect, useState } from 'react';
import axios from 'axios';
import AddModal from './AddModal';

const Bookings = () => {
  const [bookings, setBookings] = useState([]);
  const [showModal, setShowModal] = useState(false);

  useEffect(() => {
    fetchBookings();
  }, []);

  const fetchBookings = async () => {
    try {
      const res = await axios.get('/api/bookings', {
        headers: { Authorization: `Bearer ${localStorage.getItem('token')}` }
      });
      setBookings(res.data);
    } catch (err) {
      console.error('Ошибка загрузки броней:', err);
    }
  };

  const addBooking = async (newBooking) => {
    try {
      await axios.post('/api/bookings', newBooking, {
        headers: { Authorization: `Bearer ${localStorage.getItem('token')}` }
      });
      fetchBookings();
      setShowModal(false);
    } catch (err) {
      console.error('Ошибка добавления брони:', err);
      alert(err.response?.data || 'Не удалось добавить бронь');
    }
  };

  const deleteBooking = async (id) => {
    try {
      await axios.delete(`/api/bookings/${id}`, {
        headers: { Authorization: `Bearer ${localStorage.getItem('token')}` }
      });
      fetchBookings();
    } catch (err) {
      console.error('Ошибка удаления:', err);
    }
  };

  return (
    <div className="bookings">
      <table>
        <thead>
          <tr>
            <th>
              <button 
                className="add-header-btn" 
                onClick={() => setShowModal(true)}
              >
                +
              </button>
            </th>
            <th>Стол</th>
            <th>Имя</th>
            <th>Дата</th>
            <th>Время</th> 
            <th>Номер</th>
          </tr>
        </thead>
        <tbody>
          {bookings.map(b => (
            <tr key={b.id}>
              <td>
                <button 
                  className="delete-btn" 
                  onClick={() => deleteBooking(b.id)}
                >
                  -
                </button>
              </td>
              <td>{b.table_number}</td>
              <td>{b.name}</td>
              <td>{b.date}</td>
              <td>{b.time || '—'}</td>
              <td>{b.phone}</td>
            </tr>
          ))}
        </tbody>
      </table>

      {showModal && <AddModal onAdd={addBooking} onClose={() => setShowModal(false)} />}
    </div>
  );
};

export default Bookings;