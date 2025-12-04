function addRoom(type) {
    const container = document.getElementById(`${type}-rooms`);
    const entry = document.createElement('div');
    entry.className = 'room-entry';
    entry.innerHTML = `
        <input type="text" placeholder="房间号" class="room-id">
        <input type="number" placeholder="上月读数" class="last-month">
        <input type="number" placeholder="本月读数" class="current-month">
        <button onclick="removeRoom(this)">删除</button>
    `;
    container.appendChild(entry);
}

function removeRoom(button) {
    button.parentElement.remove();
}

async function calculate() {
    const electricTotal = parseFloat(document.getElementById('electricTotal').value);
    const waterTotal = parseFloat(document.getElementById('waterTotal').value);

    const getRoomData = (type) => {
        const container = document.getElementById(`${type}-rooms`);
        const entries = container.getElementsByClassName('room-entry');
        let data = [];
        for (const entry of entries) {
            const roomId = entry.querySelector('.room-id').value;
            const lastMonth = entry.querySelector('.last-month').value;
            const currentMonth = entry.querySelector('.current-month').value;
            if (roomId && lastMonth && currentMonth) {
                data.push(`${roomId}:${lastMonth},${currentMonth}`);
            }
        }
        return data.join(';');
    };

    const electricData = getRoomData('electric');
    const waterData = getRoomData('water');

    const response = await fetch('/calculate', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({
            electricData,
            electricTotal,
            waterData,
            waterTotal
        })
    });

    const result = await response.json();

    if (response.ok) {
        document.getElementById('result').textContent = 
            result.electricResult + 
            result.waterResult + 
            result.totalResult;
    } else {
        document.getElementById('result').textContent = `错误: ${result.error}`;
    }
}