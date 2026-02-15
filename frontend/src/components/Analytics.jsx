import React, { useEffect, useState } from 'react';
import axios from 'axios';
import { BarChart, Bar, XAxis, YAxis, Tooltip } from 'recharts';

const Analytics = () => {
  const [data, setData] = useState(null);

  useEffect(() => {
    const fetchAnalytics = async () => {
      try {
        const res = await axios.get('/api/analytics', {
          headers: { Authorization: `Bearer ${localStorage.getItem('token')}` }
        });
        setData(res.data);
      } catch (err) {
        console.error(err);
      }
    };
    fetchAnalytics();
  }, []);

  if (!data) return <div>Загрузка...</div>;

  const dayOrder = ['ПН', 'ВТ', 'СР', 'ЧТ', 'ПТ', 'СБ', 'ВС'];
  const chartData = dayOrder.map(day => ({
    day,
    count: data.day_counts[day] || 0
  }));

  return (
    <div className="analytics">
      <div className="analytics-layout">
        <div className="chart-container">
          <BarChart width={500} height={300} data={chartData}>
            <XAxis dataKey="day" />
            <YAxis />
            <Tooltip />
            <Bar dataKey="count" fill="#8884d8" />
          </BarChart>
        </div>

        <div className="stats-sidebar">
          <h3>Статистика недели</h3>
          <p><strong>Самый загруженный день:</strong><br />
            {data.max_day} — {data.max_count} броней
          </p>
          <p><strong>Самый свободный день:</strong><br />
            {data.min_day} — {data.min_count} броней
          </p>
          <p><strong>Всего броней:</strong> {data.total}</p>
        </div>
      </div>
    </div>
  );
};

export default Analytics;