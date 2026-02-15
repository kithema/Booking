import React from 'react';
import { Link } from 'react-router-dom';

const Layout = ({ children, logout }) => {
  return (
    <div className="app-layout">
      <header className="main-header">
        <nav className="main-nav">
          <Link to="/analytics">Аналитика</Link>
          <Link to="/bookings">Бронирование</Link>
          <button onClick={logout}>Выход</button>
        </nav>
      </header>

      <main className="main-content">
        {children}
      </main>
    </div>
  );
};

export default Layout;