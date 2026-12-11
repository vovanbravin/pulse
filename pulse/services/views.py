from django.views.generic import CreateView, ListView, DetailView, DeleteView
from django.contrib.auth.mixins import LoginRequiredMixin
from .models import Service, ServiceCheck, Check, ServiceEvent
from django.urls import reverse_lazy
from django.db.models import Q, Prefetch, OuterRef, Subquery, Count
from django.db import transaction
from django.shortcuts import get_object_or_404, render
from django.http import JsonResponse
from datetime import timedelta
from django.contrib.auth.decorators import login_required
from django.views.decorators.http import require_POST
from django.utils import timezone
from django.conf import settings


# Create your views here.


class CreateServiceView(LoginRequiredMixin, CreateView):
    login_url = settings.LOGIN_URL
    model = Service
    fields = ['title', 'url', 'interval_seconds', 'timeout_seconds']
    success_url = reverse_lazy('monitoring:services:list')
    template_name = 'monitoring/services/create.html'

    def form_valid(self, form):
        form.instance.author = self.request.user

        with transaction.atomic():
            response = super().form_valid(form)
            ServiceCheck.objects.create(service=self.object)

            event = ServiceEvent(
                author=self.request.user,
                type=ServiceEvent.Type.CREATE,
                service=self.object
            )

            event.save()

        return response


class ListServicesView(LoginRequiredMixin, ListView):
    login_url = settings.LOGIN_URL
    template_name = 'monitoring/services/list.html'
    model = Service
    context_object_name = 'services'

    def get_queryset(self):
        services = super().get_queryset().filter(author=self.request.user)

        query = self.request.GET.get('q', '').strip()

        if query:
            services = services.filter(
                Q(title__icontains=query) | Q(url__icontains=query)
            )

        latest_checks = (
            Check.objects
            .filter(checked_at__isnull=False)
            .order_by('-checked_at', '-pk')[:1]
        )

        return services.order_by('-created_at').prefetch_related(
            Prefetch(
                'checks',
                queryset=latest_checks,
                to_attr='latest_checks'
            )
        )


class DetailServiceView(LoginRequiredMixin, DetailView):
    login_url = settings.LOGIN_URL
    model = Service
    template_name = 'monitoring/services/detail.html'
    context_object_name = 'service'

    def get_queryset(self):
        return (
            super().get_queryset()
            .filter(author=self.request.user)
        )


class DeleteServiceView(LoginRequiredMixin, DeleteView):
    login_url = settings.LOGIN_URL
    success_url = reverse_lazy('monitoring:services:list')
    template_name = 'monitoring/services/delete.html'
    model = Service
    context_object_name = 'service'

    def get_queryset(self):
        return (
            super().get_queryset()
            .filter(author=self.request.user)
        ) 


@login_required(login_url=settings.LOGIN_URL)
def service_livedata(request, pk):
    service = get_object_or_404(
        Service,
        pk=pk,
        author=request.user
    )

    checks = list(
        Check.objects.filter(
            service=service,
            checked_at__isnull=False,
        ).order_by('-checked_at', '-created_at')[:10]
    )

    return render(request, 'components/services/livedata.html', {
        "checks": checks,
        "last_check": checks[0] if checks else None,
        "service": service,
    })


@login_required(login_url=settings.LOGIN_URL)
def service_pings(request, pk):
    service = get_object_or_404(
        Service,
        pk=pk,
        author=request.user
    )

    period = request.GET.get("interval", "3")

    if period not in {"3", "6", "12", "24"}:
        period = "3"

    since = timezone.now() - timedelta(hours=int(period))

    print(since)

    checks = list(
        Check.objects.filter(
            service=service,
            checked_at__gte=since,
        ).order_by("checked_at", "created_at")
    )

    return JsonResponse({
        "labels": [
            timezone.localtime(check.checked_at).strftime("%H:%M:%S")
            for check in checks
        ],
        "values": [check.latency_ms for check in checks],
    })


@login_required(login_url=settings.LOGIN_URL)
@require_POST
def service_set_enabled(request, pk):
    service = get_object_or_404(
        Service,
        pk=pk,
        author=request.user,
    )

    service.is_enabled = request.POST.get('is_enabled') == 'true'

    event = ServiceEvent(
        author=request.user,
        type=ServiceEvent.Type.SUSPEND,
        service=service
    )

    if service.is_enabled:
        ServiceCheck.objects.filter(service=service).update(
            next_check_at=timezone.now(),
        )

        event = ServiceEvent(
            author=request.user,
            type=ServiceEvent.Type.RESUME,
            service=service
        )

    event.save()

    service.save(update_fields=['is_enabled'])

    return render(
        request,
        'components/services/toggle.html',
        {'service': service},
    )


@login_required(login_url=settings.LOGIN_URL)
def services_status(request):

    last_check = (
        Check.objects
        .filter(
            service_id=OuterRef('pk'),
            checked_at__isnull=False
        ).order_by('-checked_at', '-pk')
    )

    services = (
        Service.objects
        .filter(author=request.user)
        .annotate(
            last_http_status=Subquery(
                last_check.values('http_status')[:1]
            )
        )
    )

    counts = services.aggregate(
        services_count=Count('pk'),
        available_count=Count(
            'pk',
            filter=(
                    (Q(last_http_status__gte=200, last_http_status__lt=300)
                     | Q(last_http_status__isnull=True))
                    & Q(is_enabled=True)
            )
        ),
        unavailable_count=Count(
            'pk',
            filter=(
                (Q(last_http_status__lt=200)
                 | Q(last_http_status__gte=300))
                & Q(is_enabled=True)
            ),
        ),
        suspend_count=Count(
            'pk',
            filter=(
                Q(is_enabled=False)
            ),
        ),
    )

    return render(request, 'components/status_sites.html', counts)


@login_required(login_url=settings.LOGIN_URL)
def latest_events(request):

    events = ServiceEvent.objects.filter(
        author=request.user,
    ).select_related('service').order_by('-created_at')[:5]

    return render(request, 'components/latest_events.html', {'events': events})
