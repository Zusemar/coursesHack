.DEFAULT_GOAL := help
.PHONY: help parsing checking

export SESSION

help:
	@printf '%s\n' 'make parsing                       Собрать и опубликовать внешний каталог' \
		'make checking                      Показать внутренние занятия и их session ID' \
		'make checking SESSION=go-meetup-1  Выпустить PNG и код на 1 час' \
		'make help                          Показать команды'

parsing:
	@sh scripts/update-catalog.sh --auto-publish

checking:
	@sh scripts/checking.sh

.PHONY: analytics-demo
analytics-demo:
	@DAYS="$(DAYS)" python3 scripts/analytics-demo.py
