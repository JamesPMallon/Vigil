#! /bin/bash

cd ~/code/Vigil/server/ &&
	docker compose down &&
	docker compose up --build -d &&
	cd &&
	cd ~/code/Vigil/desktop/ &&
	wails build -ldflags "-w -h -H windowsgui" -platform windows &&
	cd
