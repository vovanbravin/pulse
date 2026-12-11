from django.urls import path
from . import views

app_name = 'incidents'

urlpatterns = [
    path('', views.IncidentsListView.as_view(), name='list'),
    path('latest/', views.latest_incidents, name='latest'),
]
