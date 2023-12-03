from bot import client
from var import bot_settings, Utils

if __name__ == "__main__":
    Utils.clear()

    client.run(bot_settings["token"])
