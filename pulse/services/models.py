from django.db import models
from django.core.exceptions import ValidationError
from django.core.validators import MinValueValidator, MaxValueValidator
from django.contrib.auth import get_user_model
from datetime import datetime

User = get_user_model()

# Create your models here.


def validate_not_in_future(value):
    if value > datetime.now():
        raise ValidationError('Время создания не может быть в будущем.')


def validate_not_in_past(value):
    if value < datetime.now():
        raise ValidationError('Время проверки не может быть в прошлом.')


class Service(models.Model):
    title = models.CharField(
        'Название',
        max_length=100,
        help_text='Максимальная длина 100 символов.'
    )
    url = models.URLField('Адрес')
    interval_seconds = models.PositiveIntegerField(
        'Интервал',
        default=60,
        validators=[
            MinValueValidator(10),
            MaxValueValidator(3600)
        ],
        help_text='Минимальный интервал - 60 сек, максимальный - 3600 сек.'
    )
    timeout_seconds = models.PositiveSmallIntegerField(
        'Таймаут',
        default=10,
        validators=[
            MinValueValidator(10),
            MaxValueValidator(120)
        ],
        help_text='Минимальный таймаут - 10 сек, максимальный - 120 сек.'
    )
    author = models.ForeignKey(
        User,
        on_delete=models.CASCADE,
        verbose_name='Автор',
        related_name='services'
    )
    is_enabled = models.BooleanField('Проверки включены', default=True)
    created_at = models.DateTimeField(
        'Добавлен',
        auto_now_add=True,
        validators=[
            validate_not_in_future
        ]
    )

    class Meta:
        verbose_name = 'сервис'
        verbose_name_plural = 'Сервисы'

        constraints = [
            models.UniqueConstraint(
                fields=['author', 'title'],
                name='unique_service_title_per_author'
            ),
            models.UniqueConstraint(
                fields=['author', 'url'],
                name='unique_service_url_per_author'
            )
        ]

    def __str__(self):
        return self.title


class ServiceCheck(models.Model):
    service = models.OneToOneField(
        Service,
        on_delete=models.CASCADE,
        verbose_name='Сервис',
        primary_key=True
    )
    next_check_at = models.DateTimeField(
        'Следующая проверка',
        auto_now_add=True,
        validators=[
            validate_not_in_past
        ]
    )

    class Meta:
        verbose_name = 'проверка сервиса'
        verbose_name_plural = 'Проверки сервисов'


class Check(models.Model):
    id = models.UUIDField(primary_key=True)
    service = models.ForeignKey(
        Service,
        on_delete=models.CASCADE,
        verbose_name='Сервис',
        related_name='checks'
    )
    scheduled_at = models.DateTimeField('Запланировано')
    checked_at = models.DateTimeField('Проверено', null=True)
    http_status = models.PositiveSmallIntegerField('Статус', null=True)
    latency_ms = models.PositiveSmallIntegerField('Задержка', null=True)
    error = models.CharField('Ошибка', null=True)
    created_at = models.DateTimeField(
        'Создано',
        validators=[
            validate_not_in_future
        ]
    )

    class Meta:
        verbose_name = 'проверка'
        verbose_name_plural = 'Проверки'


class ServiceEvent(models.Model):

    class Type(models.TextChoices):
        CREATE = 'create', 'Создание нового сервиса'
        SUSPEND = 'suspend', 'Проверки приостановлены'
        RESUME = 'resume', 'Проверки возобновлены'

    author = models.ForeignKey(
        User,
        on_delete=models.CASCADE,
        verbose_name='Автор'
    )
    type = models.CharField('Тип', max_length=100, choices=Type.choices)
    service = models.ForeignKey(
        Service,
        on_delete=models.CASCADE,
        verbose_name='Сервис'
    )
    created_at = models.DateTimeField(
        'Создано',
        auto_now_add=True,
        validators=[
            validate_not_in_future
        ]
    )

    class Meta:
        verbose_name = 'событие'
        verbose_name_plural = 'События'
