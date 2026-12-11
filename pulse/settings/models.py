from django.db import models
from django.contrib.auth import get_user_model
from django.core.validators import MinValueValidator, MaxValueValidator
# Create your models here.

User = get_user_model()


class Settings(models.Model):

    TIMEZONE_CHOICES = [
        ('UTC', 'Всемирное время — UTC'),
        ('Europe/Kaliningrad', 'Калининград — UTC+02:00'),
        ('Europe/Moscow', 'Москва, Санкт-Петербург — UTC+03:00'),
        ('Europe/Samara', 'Самара — UTC+04:00'),
        ('Asia/Yekaterinburg', 'Екатеринбург — UTC+05:00'),
        ('Asia/Omsk', 'Омск — UTC+06:00'),
        ('Asia/Krasnoyarsk', 'Красноярск, Новосибирск — UTC+07:00'),
        ('Asia/Irkutsk', 'Иркутск — UTC+08:00'),
        ('Asia/Yakutsk', 'Якутск — UTC+09:00'),
        ('Asia/Vladivostok', 'Владивосток — UTC+10:00'),
        ('Asia/Magadan', 'Магадан — UTC+11:00'),
        ('Asia/Kamchatka', 'Камчатка — UTC+12:00')
    ]

    author = models.OneToOneField(
        User,
        on_delete=models.CASCADE,
        verbose_name='Автор'
    )
    default_interval = models.PositiveSmallIntegerField(
        validators=[
            MinValueValidator(60),
            MaxValueValidator(3600)
        ],
        verbose_name='Интервал',
        default=60,
        help_text='Как часто проверять доступность.'
    )
    default_timeout = models.PositiveSmallIntegerField(
        validators=[
            MinValueValidator(10),
            MaxValueValidator(120)
        ],
        verbose_name='Таймаут',
        default=10,
        help_text='Сколько ждать ответа от сервиса.'
    )
    tz_name = models.CharField(
        'Часовой пояс',
        max_length=64,
        choices=TIMEZONE_CHOICES,
        default="UTC",
        help_text=(
            'Время проверок и инцидентов будет '
            'отображаться в выбранном часовом поясе.'
        )
    )
