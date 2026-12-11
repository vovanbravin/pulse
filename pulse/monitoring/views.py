from django.views.generic import TemplateView

# Create your views here.


class OverviewView(TemplateView):
    template_name = 'monitoring/overview.html'
