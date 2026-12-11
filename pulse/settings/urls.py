from django.urls import path
from . import views

app_name = 'settings'

urlpatterns = [
    path('', views.SettingsUpdateView.as_view(), name='index')
]
