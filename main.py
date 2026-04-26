import matplotlib.pyplot as plt

labels = ['Ponmani', 'Delux Ponni', 'CO_43']
sizes = [38, 36, 26]
colors = ['#d4a843','#a7181d','#1b4d2e']

plt.pie(sizes, labels=labels, autopct='%1.1f%%', colors=colors, startangle=90)
plt.title('Distribution of Paddy Varieties')
plt.show()