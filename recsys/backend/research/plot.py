import pandas as pd
import matplotlib.pyplot as plt

# Загрузка данных из CSV-файла
data = pd.read_csv('../drinks_times.csv')

# Преобразование данных в массив NumPy для корректного индексирования
iterations = data['Drinks'].to_numpy()
durations = data['Duration'].to_numpy()

# Значение, которое хотим отметить
# highlight_iteration = 6  # Например, 50-я итерация
# highlight_duration = durations[highlight_iteration - 1]  # Так как индексация в массиве начинается с 0

# Построение графика
plt.figure(figsize=(10, 5))
plt.plot(iterations, durations, marker='o', label='Время')
plt.axhline (y=1, color='red', linestyle='--')

# Отметка конкретного значения времени
# plt.scatter(iterations[highlight_iteration - 1], highlight_duration, color='red', zorder=5)  # Красный цвет для выделения точки


# Добавление подписей и заголовка
plt.xlabel('Кол-во наименований напитков (шт.)')
plt.ylabel('Время (сек.)')
plt.title('Зависимость времени составления рекомендаций от количества наименований напитков')
plt.grid(True)
plt.legend()

# Сохранение графика в файл
plt.savefig('drinks_plot.png')

print("График сохранен")
