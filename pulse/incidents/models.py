from django.db import models

# Create your models here.


class Incident(models.Model):
    service = models.ForeignKey(
        'services.Service',
        on_delete=models.CASCADE,
        verbose_name='Сервис'
    )
    started_at = models.DateTimeField('Начало')
    resolved_at = models.DateTimeField('Конец', null=True)
    reason = models.CharField('Причина', max_length=255)

