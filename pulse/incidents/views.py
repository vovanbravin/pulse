from django.shortcuts import render
from django.contrib.auth.decorators import login_required
from .models import Incident
from django.views.generic import ListView
from django.contrib.auth.mixins import LoginRequiredMixin
from datetime import datetime, timedelta
from django.conf import settings
from django.utils import timezone


# Create your views here.

PAGINATE_BY = 5


class IncidentsListView(LoginRequiredMixin, ListView):
    login_url = settings.LOGIN_URL
    model = Incident
    context_object_name = 'incidents'
    template_name = 'monitoring/incidents/list.html'
    paginate_by = PAGINATE_BY

    def get_queryset(self):
        services = (
            super().get_queryset()
            .filter(service__author=self.request.user)
            .select_related('service').order_by('-started_at')
        )

        query = self.request.GET.get('q', '').strip()
        status = self.request.GET.get('status', '').strip()
        period = self.request.GET.get('period', '').strip()

        if query:
            services = services.filter(service__title__icontains=query)

        if status:
            services = (
                services.filter(resolved_at__isnull=True)
                if status == "active"
                else services.filter(resolved_at__isnull=False)
            )

        if period:
            now = timezone.now()

            services = (
                services.filter(
                    started_at__gte=now - timedelta(days=int(period))
                )
            )

        return services
   
    def get_context_data(self, **kwargs) -> dict[str, Any]:
        context = super().get_context_data(**kwargs)

        context["active_count"] = self.object_list.filter(
            resolved_at__isnull=True,
        ).count()

        now = timezone.now()

        context["day_count"] = self.object_list.filter(
            started_at__gte=now - timedelta(hours=24)
        ).count()

        return context


@login_required(login_url=settings.LOGIN_URL)
def latest_incidents(request):

    incidents = Incident.objects.filter(
        service__author=request.user,
    ).select_related('service').order_by('-started_at')[:5]

    return render(
        request,
        'components/latest_incidents.html',
        {'incidents': incidents}
    )
