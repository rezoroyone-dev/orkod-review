#!/bin/sh

# rm -fr /opt/PHealing/src
# cp -r /mnt/PranicServer/src /opt/PHealing/src

cd /opt/PHealing

sudo chown -R ubuntu /opt/PHealing/volumes/data/db
sudo chmod -R 777 /opt/PHealing/volumes/data/db

docker-compose build

#docker build -t phealing .


# Building zenAgenda APP
# rm -fr /opt/PHealing/src/zenAgenda
# cp -r /mnt/goApps/Agenda/src /opt/PHealing/src/zenAgenda

# cd /opt/zenAgenda

# docker build -t zen_agenda .
# docker-compose build zenAgenda


# docker-compose build