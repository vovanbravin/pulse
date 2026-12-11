from django.urls import path, include
from . import views

app_name = 'monitoring'

urlpatterns = [
    path('overview/', views.OverviewView.as_view(), name='overview'),
    path('services/', include('services.urls')),
    path("incidents/", include('incidents.urls')),
    path("settings/", include('settings.urls'))
]
