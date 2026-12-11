from django.views.generic import UpdateView
from .models import Settings
from django.urls import reverse_lazy
# Create your views here.


class SettingsUpdateView(UpdateView):
    model = Settings
    fields = ['default_interval', 'default_timeout', 'tz_name']
    template_name = 'monitoring/settings/index.html'
    context_object_name = 'settings'
    success_url = reverse_lazy('monitoring:settings:index')

    def get_object(self, queryset=...):
        return self.request.user.settings