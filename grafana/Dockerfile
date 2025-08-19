FROM grafana/grafana:11.4.0

COPY /provisioning/dashboards /etc/grafana/provisioning/dashboards
COPY /provisioning/datasources /etc/grafana/provisioning/datasources
COPY /dashboards /var/lib/grafana/dashboards
COPY grafana.ini /etc/grafana/grafana.ini

# Ensure the correct permissions
# RUN chown -R grafana:grafana /etc/grafana/provisioning /var/lib/grafana/dashboards
