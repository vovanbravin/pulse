from django.urls import path
from . import views

app_name = 'services'

urlpatterns = [
    path('', views.ListServicesView.as_view(), name='list'),
    path('add/', views.CreateServiceView.as_view(), name='create'),
    path('<int:pk>/', views.DetailServiceView.as_view(), name='detail'),
    path('<int:pk>/live', views.service_livedata, name='live'),
    path('<int:pk>/pings/', views.service_pings, name='pings'),
    path('<int:pk>/delete/', views.DeleteServiceView.as_view(), name='delete'),
    path(
        '<int:pk>/set-enabled/',
        views.service_set_enabled,
        name='set_enabled'
    ),
    path('status/', views.services_status, name='status'),
    path('latest-events/', views.latest_events, name='latest_events'),
]
