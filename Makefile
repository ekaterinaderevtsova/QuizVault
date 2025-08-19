user-deploy:
	helm upgrade --install user ./deploy/helm/user \
	   	-n default \
	   	-f ./deploy/helm/user/values.yaml \
	    -f ./deploy/helm/user/prod-values-config.yaml \
	   	-f ./deploy/helm/user/prod-values-secrets.yaml

user-db-deploy:
	helm upgrade --install user-db ./deploy/helm/user-db \
	   	-n default \
	   	-f ./deploy/helm/user-db/values.yaml \
	   	-f ./deploy/helm/user-db/prod-values-secrets.yaml

classroom-deploy:
	helm upgrade --install classroom ./deploy/helm/classroom \
	   	-n default \
	   	-f ./deploy/helm/classroom/values.yaml \
	    -f ./deploy/helm/classroom/prod-values-config.yaml \
	   	-f ./deploy/helm/classroom/prod-values-secrets.yaml

classroom-db-deploy:
	helm upgrade --install classroom-db ./deploy/helm/classroom-db \
	   	-n default \
	   	-f ./deploy/helm/classroom-db/values.yaml \
	   	-f ./deploy/helm/classroom-db/prod-values-secrets.yaml

telegram-bot-deploy:
	helm upgrade --install telegram-bot ./deploy/helm/telegram-bot \
	   	-n default \
	   	-f ./deploy/helm/telegram-bot/values.yaml \
	    -f ./deploy/helm/telegram-bot/prod-values-config.yaml \
	   	-f ./deploy/helm/telegram-bot/prod-values-secrets.yaml

gateway-deploy:
	helm upgrade --install gateway ./deploy/helm/gateway \
	   	-n default \
	   	-f ./deploy/helm/gateway/values.yaml \
	   	-f ./deploy/helm/gateway/prod-values-secrets.yaml

upload-images:
	docker buildx build --platform linux/amd64 -t moon1it/user:latest --push ./user
	docker buildx build --platform linux/amd64 -t moon1it/classroom:latest --push ./classroom
	docker buildx build --platform linux/amd64 -t moon1it/telegram_bot:latest --push ./telegram-bot
