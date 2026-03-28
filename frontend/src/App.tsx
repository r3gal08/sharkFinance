import { useState, useEffect } from 'react';
import { ImportCSV, GetTransactions } from "../wailsjs/go/main/App";
import { models } from "../wailsjs/go/models";
import './App.css';

function App() {
    const [transactions, setTransactions] = useState<models.Transaction[]>([]);
    const [status, setStatus] = useState("Ready");

    const loadData = () => {
        GetTransactions()
            .then(data => setTransactions(data || []))
            .catch(err => setStatus("Error loading: " + err));
    };

    useEffect(() => {
        loadData();
    }, []);

    const handleImport = () => {
        setStatus("Importing...");
        // In a real app we'd use a file dialog, but we'll hardcode for this demo
        ImportCSV("data/cibc.csv")
            .then(res => {
                setStatus(res);
                loadData();
            })
            .catch(err => setStatus("Import failed: " + err));
    };

    return (
        <div id="App">
            <header className="header">
                <h1>SharkFinance</h1>
                <div className="controls">
                    <button onClick={handleImport} className="btn">📥 Import `data/cibc.csv`</button>
                    <span className="status">{status}</span>
                </div>
            </header>
            
            <div className="table-container">
                <table className="tx-table">
                    <thead>
                        <tr>
                            <th>Date</th>
                            <th>Description</th>
                            <th>Category</th>
                            <th className="amount">Amount ($)</th>
                        </tr>
                    </thead>
                    <tbody>
                        {transactions.map((tx, idx) => (
                            <tr key={tx.id || idx}>
                                <td>{tx.date.split('T')[0]}</td>
                                <td>{tx.description}</td>
                                <td><span className="badge">{tx.category}</span></td>
                                <td className={`amount ${tx.amount < 0 ? 'negative' : 'positive'}`}>
                                    {tx.amount.toFixed(2)}
                                </td>
                            </tr>
                        ))}
                        {transactions.length === 0 && (
                            <tr>
                                <td colSpan={4} className="empty-state">No transactions found. Import to start.</td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </div>
    );
}

export default App;
