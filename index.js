const express = require('express');
const app = express();

app.get('/', (req, res) => {
    res.json({ message: 'API is running' });
});

app.get('/health', (req, res) => {
    res.json({ message: 'healthy' });
});

app.get('/me', (req, res) => {
    res.json({
        name: 'Seung-wa Akpan',
        email: 'victorakpan169@gmail.com',
        github: 'https://github.com/seung-waedet'
    });
});

const PORT = process.env.PORT || 3000;
app.listen(PORT, () => console.log(`Server running on port ${PORT}`));