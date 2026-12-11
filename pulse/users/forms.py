from django.contrib.auth.forms import UserCreationForm
from .models import User
from django.db import transaction
from settings.models import Settings


class RegisterForm(UserCreationForm):
    class Meta:
        model = User
        fields = ('username', 'email')

    def save(self, commit=True):
        if not commit:
            return super().save(commit=False)

        with transaction.atomic():
            user = super().save(commit=True)
            Settings.objects.create(author=user)

        return user