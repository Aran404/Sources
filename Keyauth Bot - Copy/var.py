import os
import json
from typing import Union
from discord import app_commands
from time import gmtime, strftime


Config = json.load(open("Data/Config.json"))

discord_settings = Config["discord_bot"]
bot_settings = Config["discord_bot"]["bot_settings"]
payment_methods = list(dict(discord_settings["payment_methods"]).keys())

PaymentMethods = list()

for i, v in enumerate(payment_methods):
    PaymentMethods.append(app_commands.Choice(name=v, value=i))


class Utils:
    @staticmethod
    def clear() -> None:
        os.system("cls" if os.name == "nt" else "clear")

    @staticmethod
    def get_time() -> str:
        return strftime("%H:%M:%S", gmtime())

    @staticmethod
    def set_title(*content, seperator: Union[str, None] = "^|") -> None:
        if os.name == "nt":
            os.system(f"title {f' {seperator} '.join(map(str, content))}")
