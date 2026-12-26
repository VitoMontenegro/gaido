package identity

import "strings"

// givenNames — поширені імена. За ними відрізняємо імʼя від прізвища, коли їх
// переплутано місцями в акаунті («Лозова» / «Наталія») або акаунт названо інакше.
var givenNames = func() map[string]bool {
	out := map[string]bool{}
	for _, n := range strings.Fields(givenNamesList) {
		out[nameKey(n)] = true
	}
	return out
}()

func isGivenName(s string) bool {
	return givenNames[nameKey(s)]
}

const givenNamesList = `
Аліна Аліса Алла Альбіна Анастасія Ангеліна Анжела Анжеліка Анна Антоніна Аня Богдана Божена Вадим
Валентина Валерія Варвара Василина Віра Вікторія Віолетта Віта Віталіна Влада Владислава Галина Ганна Дана
Дарина Дарія Діана Ева Єва Євгенія Єлизавета Емілія Жанна Зінаїда Злата Зоряна Зоя Іванна Інга Інна Ірина
Ія Калина Камілла Кароліна Катерина Катаріна Кіра Клавдія Крістіна Христина Ксенія Лада Лариса Леся Лідія Лілія Ліна
Людмила Любов Ляна Майя Маргарита Марина Марія Марта Мар'яна Меланія Мирослава Мілана Міла Надія Наталія Наталя
Ніка Ніна Оксана Олександра Олена Олеся Ольга Орися Поліна Регіна Рената Рімма Роксолана Руслана Світлана Слава Сніжана
Соломія Софія Стефанія Таїсія Тамара Таня Тереса Тетяна Уляна Юлія Юліана Яна Ярина Ярослава
Анатолій Андрій Антон Артем Артур Богдан Борис Вадим Валентин Валерій Василь Віктор Віталій Владислав
Володимир В'ячеслав Геннадій Георгій Григорій Данило Денис Дмитро Едуард Євген Євгеній Іван Ігор Ілля Кирило
Костянтин Леонід Любомир Максим Марко Мар'ян Микита Микола Мирослав Михайло Назар Назарій Олег Олександр
Олексій Олесь Орест Остап Павло Петро Роберт Роман Рома Ростислав Руслан Сергій Станіслав Степан Тарас Тимофій
Тимур Федір Філіп Юрій Юліан Яків Ярослав
Alex Alexander Alexandra Alina Alisa Alona Anastasia Andrew Andrey Andrii Andriy Angela Anna Anton Artem Bogdan
Daria Daryna Denis Diana Dmitry Dmytro Elena Elizaveta Eugene Eugenia Eva Evgeniy Evgeniya Galina Hanna
Helena Igor Ihor Inna Irina Iryna Iuliia Ivan Ivanna Julia Karina Katarina Kateryna Katerina Katya Khrystyna
Kristina Ksenia Kyrylo Lana Larisa Larysa Lesia Lesya Lidiya Lidiia Liudmyla Ludmila Lyudmyla Maksym Maria Mariia
Mariya Marianna Marina Maryna Maxim Michael Mikhail Mykhailo Mykhaylo Mykola Nadia Nadiia Natalia Nataliia Nataliya Natalya
Nazar Nazarii Nina Oksana Oleg Oleh Oleksandr Oleksandra Oleksii Olena Olga Olha Pavel Pavlo Petro Polina Roman Ruslan
Sergey Sergii Serhii Sergio Sofia Solomiia Stanislav Svetlana Svitlana Tania Tanya Taras Tatiana Tetiana Tetyana
Valentina Valentyna Valeria Valeriia Vasyl Victor Victoria Viktor Viktoriia Vira Vitalii Vitaliy Vladyslav Vladimir
Volodymyr Yana Yaroslav Yevhen Yevheniia Yulia Yuliia Yuliya Yurii Yuriy Zhanna Zlata Zoryana
Александр Александра Алексей Алёна Анастасия Андрей Валерий Виктор Виктория Виталий Владимир Геннадий Дарья Дмитрий
Евгений Евгения Екатерина Елена Игорь Ирина Кирилл Константин Ксения Лидия Лилия Мария Михаил Надежда Наталья
Никита Николай Павел Пётр Сергей Светлана София Татьяна Юлия Юрий`
