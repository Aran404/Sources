import openpyxl
from var import *
import discord
import httpx
from datetime import datetime
from logger import EmbedLogger
from discord import app_commands
from calculator import solve_equation

guild_id = bot_settings["guild_id"]


class MyClient(discord.Client):
    def __init__(self, *, intents: discord.Intents):
        super().__init__(intents=intents)
        self.tree = app_commands.CommandTree(self)

    async def setup_hook(self):
        self.tree.copy_global_to(guild=discord.Object(guild_id))
        await self.tree.sync(guild=discord.Object(guild_id))


intents = discord.Intents.default()
client = MyClient(intents=intents)


async def check_owner(interaction: discord.Interaction) -> bool:
    return str(interaction.user.id) in list(discord_settings["owner_ids"])


class MobileCopy(discord.ui.View):
    def __init__(self, *, timeout: Union[float, None] = 180, address: str):
        super().__init__(timeout=timeout)
        self.address = address

    @discord.ui.button(label="Mobile", style=discord.ButtonStyle.blurple, emoji="📱")
    async def mobile_copy(
        self, interaction: discord.Interaction, button: discord.ui.Button
    ):
        return await interaction.response.send_message(
            content=self.address, ephemeral=True
        )


@client.tree.command(
    name="payment",
    description="Get Payment Methods",
)
@app_commands.describe(method="Desired Payment Method", amount="Desired Amount To Pay", customer="The Customer.")
@app_commands.choices(method=PaymentMethods)
async def payment(
    interaction: discord.Interaction, method: app_commands.Choice[int], amount: str, customer: discord.User,
):
    if not await check_owner(interaction):
        return await interaction.response.send_message(embed=EmbedLogger.unauth)

    amount = solve_equation(amount)

    colour = (
        int(str(discord_settings["logger"]["embed_color"]).replace("#", "0x"), 0)
        if discord_settings["logger"]["embed_color"] != ""
        else discord.Color.blurple()
    )

    view = MobileCopy(address=discord_settings["payment_methods"][method.name])

    file_path = "Data/Ledger.xlsx"
    workbook = openpyxl.load_workbook(file_path)

    income = workbook["Income"]

    spent = get_amount_user_spent(income, str(customer.id))

    workbook.close()

    _amount = float(amount)
    _discount = 1.0 - discount(spent[0])
    _amount *= _discount

    embed = discord.Embed(
        color=colour,
        title="Please complete the transaction to recieve your product.",
        description=f"Please send **${_amount}**{f' (*{int(discount(spent[0]) * 100)}% Discount*)' if int(discount(spent[0]) * 100) != 0 else ''} to the following **{method.name}** address. {'Please send as **Family & Friends**, if we do not recieve as this, we will not be able to proccess your order.' if method.name.lower() == 'paypal' else ''}\n\n**{discord_settings['payment_methods'][method.name]}**",
        timestamp=datetime.now(),
    )

    return await interaction.response.send_message(embed=embed, view=view, content=customer.mention)


@client.tree.command(
    name="payment-complete",
    description="Update ledger.",
)
@app_commands.describe(user="Customers User ID.")
@app_commands.describe(type="Type of sale.")
@app_commands.describe(seller="Who sold it.")
@app_commands.describe(amount="Amount they spent.")
@app_commands.describe(item="What the customer bought.")
async def payment_complete(
    interaction: discord.Interaction,
    amount: int,
    item: str,
    type: Types,
    seller: Literal["Aran", "Mortalz"],
    user: str = "",
):
    if not await check_owner(interaction):
        return await interaction.response.send_message(embed=EmbedLogger.unauth)

    amount = solve_equation(str(amount))

    file_path = "Data/Ledger.xlsx"
    workbook = openpyxl.load_workbook(file_path)

    sheet = workbook["Income"]

    current_date = datetime.now().strftime("%m/%d/%Y")

    row_number = sheet.max_row + 1

    sheet[f"A{row_number}"] = item
    sheet[f"B{row_number}"] = user
    sheet[f"C{row_number}"] = f"${amount}"
    sheet[f"D{row_number}"] = type
    sheet[f"E{row_number}"] = seller
    sheet[f"F{row_number}"] = percent(type, seller)
    sheet[f"G{row_number}"] = current_date
    sheet[f"H{row_number}"] = False

    workbook.save(file_path)
    workbook.close()

    await interaction.response.send_message(
        embed=EmbedLogger.info(
            "Successfully Editted Ledger",
            f"You now have {row_number-2} sale{'s' if row_number-2 != 1 else ''}.",
        )
    )

@client.tree.command(
    name="write-expense",
    description="Update ledger.",
)
@app_commands.describe(expense="What you purchased.")
@app_commands.describe(amount="Amount spent.")
async def expense(
    interaction: discord.Interaction,
    expense: str,
    amount: int,
):
    if not await check_owner(interaction):
        return await interaction.response.send_message(embed=EmbedLogger.unauth)

    amount = solve_equation(str(amount))

    file_path = "Data/Ledger.xlsx"
    workbook = openpyxl.load_workbook(file_path)

    sheet = workbook["Expenses"]

    current_date = datetime.now().strftime("%m/%d/%Y")

    row_number = sheet.max_row + 1
    sheet[f"A{row_number}"] = expense
    sheet[f"B{row_number}"] = f"${amount}"
    sheet[f"c{row_number}"] = current_date

    workbook.save(file_path)
    workbook.close()

    await interaction.response.send_message(
        embed=EmbedLogger.info(
            "Successfully Editted Ledger", f"You now have {row_number - 2} expenses."
        )
    )


def calculate_money(section: openpyxl.Workbook, part: str) -> float:
    total = 0.0

    for cell in section[part]:
        if not (cell.value is None):
            if "$" in str(cell.value):
                cell.value = cell.value.replace("$", "")

            if str(cell.value).isdigit():
                total += float(cell.value)

    return total


def get_amount_seller(
    section: openpyxl.Workbook, name: Literal["Aran", "Mortalz"]
) -> float:
    total = 0.0

    for _, cell in enumerate(section["E"], start=1):
        if (
            not (cell.value is None)
            and isinstance(cell.value, (str))
            and cell.value != ""
        ):
            if cell.value == name:
                total += 1

    return total


def get_amount_made(
    section: openpyxl.Workbook, name: Literal["Aran", "Mortalz"]
) -> float:
    total = 0.0

    for index, cell in enumerate(section["E"], start=1):
        if not (cell.value is None) and isinstance(cell.value, str):
            if cell.value == "Mortalz" or cell.value == "Aran":
                made_cell = section.cell(row=index, column=3)
                percent_cell = section.cell(row=index, column=6)

                made = made_cell.value
                percent_str = str(percent_cell.value).replace("%", "")

                if "$" in str(made):
                    made = float(str(made).replace("$", ""))
                else:
                    made = float(made)

                if cell.value == name:
                    total += made * (float(percent_str) / 100)
                else:
                    total += made * ((100 - float(percent_str)) / 100)

    return total

def get_total_payout(
    section: openpyxl.Workbook, name: Literal["Aran", "Mortalz"]
) -> float:
    total = 0.0

    for index, cell in enumerate(section["E"], start=1):
        if not (cell.value is None) and isinstance(cell.value, str):
            if cell.value == "Mortalz" or cell.value == "Aran":
                paid_out_cell = section.cell(row=index, column=8)

                if bool(paid_out_cell.value) == True:
                    continue

                made_cell = section.cell(row=index, column=3)
                percent_cell = section.cell(row=index, column=6)

                made = made_cell.value
                percent_str = str(percent_cell.value).replace("%", "")

                if "$" in str(made):
                    made = float(str(made).replace("$", ""))
                else:
                    made = float(made)

                if cell.value == name:
                    total += made * (float(percent_str) / 100)
                else:
                    total += made * ((100 - float(percent_str)) / 100)

    return total


def get_amount_user_spent(section: openpyxl.Workbook, userID: str) -> tuple:
    total = 0.0
    sales = 0.0

    for index, cell in enumerate(section["B"], start=1):
        if not (cell.value is None) and isinstance(cell.value, str):
            if str(cell.value) == userID:
                spent_cell = section.cell(row=index, column=3)

                spent = spent_cell.value

                if "$" in str(spent):
                    spent = float(str(spent).replace("$", ""))
                else:
                    spent = float(spent)

                total += spent
                sales += 1

    return total, sales


@client.tree.command(
    name="get-amount-spent",
    description="Gets the amount you spent (Attached to your discord account).",
)
async def amount_spent(interaction: discord.Interaction):
    file_path = "Data/Ledger.xlsx"
    workbook = openpyxl.load_workbook(file_path)

    income = workbook["Income"]

    spent = get_amount_user_spent(income, str(interaction.user.id))

    workbook.close()

    embed = EmbedLogger.info(
        interaction.user.name,
        f"""
    **Information**

    >  **Total Purchases**: **{int(spent[1])}**
    >  **Total Spent**: **${round(spent[0], 2)}**

    **Discounts**

    > **Current Discount**: **{int(discount(spent[0])*100)}%**
    > **Next Discount**: **{int(get_next_discount(spent[0])[1]*100)}%**
    > **Amount Till Next Discount**: **${round(get_next_discount(spent[0])[0], 2)}**
        """,
    )

    await interaction.response.send_message(embed=embed, ephemeral=True)

@client.tree.command(
    guild=discord.Object(id=guild_id),
    name="pay-out",
    description="Flag payments as paid out.",
)
async def paid_out(
    interaction: discord.Interaction,
):
    if not await check_owner(interaction):
        return await interaction.response.send_message(embed=EmbedLogger.unauth)
    
    file_path = "Data/Ledger.xlsx"
    workbook = openpyxl.load_workbook(file_path)

    income = workbook["Income"]

    mortalz_owed = float(get_total_payout(income, "Mortalz"))
    aran_owed = float(get_total_payout(income, "Aran"))

    max_row = income.max_row

    for row in range(3, max_row + 1):
        income.cell(row=row, column=8, value=True)

    workbook.save(file_path)
    workbook.close()

    embed = EmbedLogger.info(
        "Pay Out",
        f"""
    **Aran** is owed -> **${aran_owed}**
    **Mortalz** is owed -> **${mortalz_owed}**
        """,
    )

    await interaction.response.send_message(embed=embed)

@client.tree.command(
    name="get-ledger-info",
    description="Gets the ledger information.",
)
async def ledger_info(interaction: discord.Interaction):
    if not await check_owner(interaction):
        return await interaction.response.send_message(embed=EmbedLogger.unauth)

    file_path = "Data/Ledger.xlsx"
    workbook = openpyxl.load_workbook(file_path)

    expenses = workbook["Expenses"]
    income = workbook["Income"]

    expenses_dollars = calculate_money(expenses, "B")
    income_dollars = calculate_money(income, "C")

    workbook.close()

    embed = EmbedLogger.info(
        "Ledger Information",
        f"""
    **Expenses**

    > **Total Spent**: **${round(expenses_dollars, 2)}**
    > **Total Expenses**: **{expenses.max_row - 2}**

    **Income**

    > **Total Made**: **${round(income_dollars, 2)}**
    > **Total Sales**: **{income.max_row - 3}**

    **Aran**

    > **Amount Made**: **${get_amount_made(income, "Aran")}**
    > **Pending Payout**: **${float(get_total_payout(income, "Aran"))}**
    > **Handled Sales**: **{int(get_amount_seller(income, "Aran")) - 1}**

    **Mortalz**

    > **Amount Made**: **${get_amount_made(income, "Mortalz")}**
    > **Pending Payout**: **${float(get_total_payout(income, "Mortalz"))}**
    > **Handled Sales**: **{int(get_amount_seller(income, "Mortalz"))}**

    **Information**

    > **Total Profit**: **${round(income_dollars - expenses_dollars, 2)}**
        """,
    )

    await interaction.response.send_message(embed=embed)


@client.tree.command(
    guild=discord.Object(id=guild_id),
    name="sellix",
    description="Redeem Sellix Order.",
)
@app_commands.describe(invoice="The Invoice ID you recieved for your order.")
async def complete_order(
    interaction: discord.Interaction,
    invoice: str,
):
    Failed = EmbedLogger.error(
        "Unable To Complete Order",
        f"The Invoice ID **{invoice}** can **not** be redeemed.",
    )

    header = {
        "authorization": "Bearer 3jwjwpMzVuZr5OAK4Si0yKOwZ2wOOjDjHfIPw6LoZUV8uo509oV0lZUldPfs8KOx",
        "X-Sellix-Merchant": "Boostio",
    }
    order = httpx.get("https://dev.sellix.io/v1/orders/" + invoice, headers=header)

    order = order.json()

    if order["status"] != 200:
        return await interaction.response.send_message(embed=Failed)

    verified = False

    for s in order["data"]["order"]["status_history"]:
        if s["status"] == "COMPLETED":
            verified = True

    if not verified:
        return await interaction.response.send_message(embed=Failed)

    if invoice in open("Data/used_invoices.txt").read().splitlines():
        return await interaction.response.send_message(embed=Failed)

    with open("Data/used_invoices.txt", "a") as f:
        f.write(invoice + "\n")

    role_id = int(Config["discord_bot"]["complete"]["customer_role_id"])
    role = interaction.guild.get_role(role_id)

    if role:
        member = await interaction.guild.fetch_member(interaction.user.id)

        await member.add_roles(role)

    file_path = "Data/Ledger.xlsx"
    workbook = openpyxl.load_workbook(file_path)

    sheet = workbook["Income"]

    current_date = datetime.now().strftime("%m/%d/%Y")

    row_number = sheet.max_row + 1

    sheet[f"A{row_number}"] = order["data"]["order"]["product_title"]
    sheet[f"B{row_number}"] = str(interaction.user.id)
    sheet[f"C{row_number}"] = f'${order["data"]["order"]["total"]}'
    sheet[f"D{row_number}"] = ""
    sheet[f"E{row_number}"] = "Sellix"
    sheet[f"F{row_number}"] = ""
    sheet[f"G{row_number}"] = current_date
    sheet[f"H{row_number}"] = True

    workbook.save(file_path)
    workbook.close()

    file_path = "Data/Ledger.xlsx"
    workbook = openpyxl.load_workbook(file_path)
    sheet = workbook["Income"]

    spent = get_amount_user_spent(sheet, str(interaction.user.id))

    embed = EmbedLogger.info(
        "Successfully Redeemed Sellix Invoice",
        f"""
    **Information**

    >  **Total Purchases**: **{int(spent[1])}**
    >  **Total Spent**: **${round(spent[0], 2)}**

    **Discounts**

    > **Current Discount**: **{int(discount(spent[0])*100)}%**
    > **Next Discount**: **{int(get_next_discount(spent[0])[1]*100)}%**
    > **Amount Till Next Discount**: **${round(get_next_discount(spent[0])[0], 2)}**
        """,
    )

    await interaction.response.send_message(embed=embed)

    workbook.close()


@client.tree.command(
    guild=discord.Object(id=guild_id),
    name="redeem-role",
    description="Get your loyalty role. This will be used for your discounts.",
)
async def redeem(
    interaction: discord.Interaction,
):
    file_path = "Data/Ledger.xlsx"
    workbook = openpyxl.load_workbook(file_path)

    income = workbook["Income"]

    spent = get_amount_user_spent(income, str(interaction.user.id))
    role_id = get_discount_role(discount(spent[0]))

    if role_id == 0.0:
        Failed = EmbedLogger.error(
            "Unable To Give Loyalty Role",
            f"""
You do not currently qualify for a loyalty discount. You have only spent **${round(spent, 2)}**.
You only need to spend **${round(get_next_discount(spent[0])[0], 2)}** to get a discount!
            """,
        )

        return await interaction.response.send_message(embed=Failed)

    workbook.close()

    role = interaction.guild.get_role(int(role_id))

    if role:
        member = await interaction.guild.fetch_member(interaction.user.id)

        await member.add_roles(role)

    Success = EmbedLogger.success(
        "Successfully Gave Loyalty Role",
        f"""
Congratulations on receiving the **{role.name}** role!
Benefit from a **{int(discount(spent[0])*100)}%** discount with each purchase.
You're just **${round(get_next_discount(spent[0])[0], 2)}** away from unlocking the next discount!
        """,
    )

    return await interaction.response.send_message(embed=Success)

@client.tree.command(
    guild=discord.Object(id=guild_id),
    name="complete",
    description="Order Complete.",
)
@app_commands.describe(customer="Customer")
async def complete(
    interaction: discord.Interaction,
    customer: discord.User,
):
    if not await check_owner(interaction):
        return await interaction.response.send_message(
            embed=EmbedLogger.unauth(),
            ephemeral=False,
        )

    role_id = int(Config["discord_bot"]["complete"]["customer_role_id"])
    role = interaction.guild.get_role(role_id)

    if role:
        member = await interaction.guild.fetch_member(customer.id)

        await member.add_roles(role)

    return await interaction.response.send_message(
        content=customer.mention,
        embed=EmbedLogger.success(
            "Successfully Completed Your Order",
            f"""

Hello {customer.name} 👋,

**We have successfully sent you your product!**

> *Your order has been successfully processed. We hope you enjoy your purchase to the fullest.*

**Thank you for your order.**

> *Your business is greatly appreciated, and we are committed to providing you with the best service possible. If you have any questions or need any further assistance, please do not hesitate to reach out to us.*


*We would like to know how we did. Please drop us a review in <#{Config["discord_bot"]["complete"]["vouches_channel_id"]}>.*

Have a great day.
""",
        ),
        ephemeral=False,
    )
