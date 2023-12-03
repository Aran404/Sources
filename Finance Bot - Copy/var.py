import os
import json
from sellix import Sellix
from typing import Union, Literal, Tuple
from discord import app_commands
from time import gmtime, strftime

Types = Literal["Tool", "Boosts", "Nitro Tokens", "Serials", "Spotify"]

AranTable = {
    "Tool": 60.0,
    "Serials": 50.0,
    "Nitro Tokens": 75.0,
    "Boosts": 30.0,
    "Spotify": 60.0,
}

MortalzTable = {
    "Tool": 40.0,
    "Serials": 50.0,
    "Nitro Tokens": 75.0,
    "Boosts": 70.0,
    "Spotify": 40.0,
}

DiscountTable = {100.0: 0.10, 250.0: 0.15, 500.0: 0.25, 1000.0: 0.30}

Config = json.load(open("Data/Config.json"))

RoleDiscountTable = {
    0.10: Config["discord_bot"]["complete"]["100_role_id"],
    0.15: Config["discord_bot"]["complete"]["250_role_id"],
    0.25: Config["discord_bot"]["complete"]["500_role_id"],
    0.30: Config["discord_bot"]["complete"]["1000_role_id"],
}

discord_settings = Config["discord_bot"]
bot_settings = Config["discord_bot"]["bot_settings"]
payment_methods = list(dict(discord_settings["payment_methods"]).keys())

PaymentMethods = list()

for i, v in enumerate(payment_methods):
    PaymentMethods.append(app_commands.Choice(name=v, value=i))


def get_discount_role(discount: float) -> int:
    if not (discount in RoleDiscountTable.keys()):
        return 0.0

    return RoleDiscountTable[discount]


def discount(spent: float) -> float:
    current_discount = 0.0

    for value in DiscountTable.keys():
        if spent >= float(value):
            current_discount = float(DiscountTable[value])

    return current_discount


def get_next_discount(spent: float) -> tuple:
    dc = discount(spent)

    if dc == 0:
        return 100 - spent, 0

    keys_list = list(DiscountTable.keys())

    for index, x in enumerate(keys_list):
        if DiscountTable[x] == dc:
            if index + 1 < len(keys_list):
                next_discount_key = keys_list[index + 1]
                return (
                    float(next_discount_key) - spent,
                    DiscountTable[next_discount_key],
                )
            else:
                return 0, 0

    return 0, 0


def percent(type: Types, seller: Literal["Aran", "Mortalz"]) -> float:
    if seller == "Aran":
        return AranTable[type]

    return MortalzTable[type]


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
